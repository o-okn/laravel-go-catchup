package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedFromProjectsToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/projects").AssertRedirect("/login")
}

func TestTheProjectListShowsOnlyTheUsersProjects(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	owned := client.Create(factories.Project.For("owner", user), func(p *models.Project) { p.Name = "Owned" })
	joined := client.Create(factories.Project, func(p *models.Project) { p.Name = "Joined" })
	addMember(t, client, &joined, &user)
	client.Create(factories.Project, func(p *models.Project) { p.Name = "Someone else's" })

	client.ActingAs(&user).Get("/projects").
		AssertOK().
		AssertInertia("projects/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("projects", 2).
				First("projects", func(p *webtest.JSON) {
					p.Equals("id", joined.ID).Equals("members_count", 2).Etc()
				})
		}).
		AssertProp("projects.1.id", owned.ID)
}

func TestUsersCanCreateAProjectAndBecomeItsOwner(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/projects/create").AssertOK().AssertInertia("projects/Create")

	res := client.ActingAs(&user).Post("/projects", url.Values{
		"name":        {"Launch"},
		"description": {"Ship the first release."},
	})

	project, err := model.Query[models.Project]().WhereEq("name", "Launch").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(projectPath(&project))

	client.AssertDatabaseHas("projects", db.Values{"id": project.ID, "owner_id": user.ID, "description": "Ship the first release."})
	client.AssertDatabaseHas("project_user", db.Values{"project_id": project.ID, "user_id": user.ID, "role": models.RoleOwner})
}

func TestAProjectNeedsAName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/projects/create").
		Post("/projects", url.Values{"name": {""}, "description": {"No name."}}).
		AssertRedirectBackWithErrors("name")

	client.ActingAs(&user).From("/projects/create").
		Post("/projects", url.Values{"name": {strings.Repeat("a", 256)}}).
		AssertRedirectBackWithErrors("name")

	client.AssertDatabaseCount("projects", 0)
}

func TestMembersCanViewAProjectButNotChangeIt(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	path := projectPath(&project)

	client.ActingAs(&member).Get(path).
		AssertOK().
		AssertInertia("projects/Show").
		AssertProp("project.id", project.ID).
		AssertProp("members.0.id", project.OwnerID).
		AssertProp("members.0.join.role", models.RoleOwner).
		AssertProp("members.1.id", member.ID).
		AssertPropMissing("members.0.password").
		AssertProp("can", map[string]bool{"update": false, "delete": false, "manageMembers": false})

	client.ActingAs(&member).Get(path + "/edit").AssertForbidden()
	client.ActingAs(&member).Put(path, url.Values{"name": {"Renamed"}}).AssertForbidden()
	client.ActingAs(&member).Delete(path).AssertForbidden()

	client.AssertDatabaseHas("projects", db.Values{"id": project.ID, "name": project.Name})
}

func TestOutsidersCannotSeeAProject(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	outsider := client.Create(factories.User)
	path := projectPath(&project)

	client.ActingAs(&outsider).Get(path).AssertNotFound()
	client.ActingAs(&outsider).Get(path + "/edit").AssertNotFound()
	client.ActingAs(&outsider).Put(path, url.Values{"name": {"Renamed"}}).AssertNotFound()
	client.ActingAs(&outsider).Delete(path).AssertNotFound()

	client.AssertModelExists(&project)
}

func TestTheOwnerCanEditAProject(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	path := projectPath(&project)

	client.ActingAs(&owner).Get(path).
		AssertOK().
		AssertProp("can", map[string]bool{"update": true, "delete": true, "manageMembers": true})

	client.ActingAs(&owner).Get(path+"/edit").
		AssertOK().
		AssertInertia("projects/Edit").
		AssertProp("project.name", project.Name)

	client.ActingAs(&owner).Put(path, url.Values{"name": {"Renamed"}, "description": {""}}).
		AssertRedirect(path)

	client.AssertDatabaseHas("projects", db.Values{"id": project.ID, "name": "Renamed", "description": nil})
}

func TestUpdatingAProjectValidatesTheName(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	path := projectPath(&project)

	client.ActingAs(&owner).From(path+"/edit").
		Put(path, url.Values{"name": {""}}).
		AssertRedirectBackWithErrors("name")

	client.AssertDatabaseHas("projects", db.Values{"id": project.ID, "name": project.Name})
}

func TestTheOwnerCanDeleteAProject(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))

	client.ActingAs(&owner).Delete(projectPath(&project)).AssertRedirect("/projects")

	client.AssertModelMissing(&project)
	client.AssertDatabaseMissing("project_user", db.Values{"project_id": project.ID})
}

func projectPath(project *models.Project) string {
	return fmt.Sprintf("/projects/%d", project.ID)
}

func addMember(t *testing.T, client *laraveltest.Client, project *models.Project, user *models.User) {
	t.Helper()

	if err := model.AttachWith(client.Context(), project, "members", map[int64]db.Values{
		user.ID: {"role": models.RoleMember},
	}); err != nil {
		t.Fatal(err)
	}
}
