package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheOwnerCanAddAMemberByEmail(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	newcomer := client.Create(factories.User)

	client.ActingAs(&owner).Post(projectPath(&project)+"/members", url.Values{"email": {newcomer.Email}}).
		AssertRedirect(projectPath(&project))

	client.AssertDatabaseHas("project_user", db.Values{"project_id": project.ID, "user_id": newcomer.ID, "role": models.RoleMember})
}

func TestAddingAMemberValidatesTheEmail(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	path := projectPath(&project)

	for _, email := range []string{"", "not-an-email", "nobody@example.com", member.Email, owner.Email} {
		client.ActingAs(&owner).From(path).
			Post(path+"/members", url.Values{"email": {email}}).
			AssertRedirectBackWithErrors("email")
	}

	client.AssertDatabaseCount("project_user", 2)
}

func TestMembersCannotManageMembers(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	member := client.Create(factories.User)
	other := client.Create(factories.User)
	addMember(t, client, &project, &member)
	addMember(t, client, &project, &other)
	newcomer := client.Create(factories.User)
	path := projectPath(&project)

	client.ActingAs(&member).Post(path+"/members", url.Values{"email": {newcomer.Email}}).AssertForbidden()
	client.ActingAs(&member).Delete(fmt.Sprintf("%s/members/%d", path, other.ID)).AssertForbidden()

	client.AssertDatabaseMissing("project_user", db.Values{"project_id": project.ID, "user_id": newcomer.ID})
	client.AssertDatabaseHas("project_user", db.Values{"project_id": project.ID, "user_id": other.ID})
}

func TestOutsidersCannotManageMembers(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	outsider := client.Create(factories.User)
	path := projectPath(&project)

	client.ActingAs(&outsider).Post(path+"/members", url.Values{"email": {outsider.Email}}).AssertNotFound()
	client.ActingAs(&outsider).Delete(fmt.Sprintf("%s/members/%d", path, member.ID)).AssertNotFound()

	client.AssertDatabaseMissing("project_user", db.Values{"project_id": project.ID, "user_id": outsider.ID})
	client.AssertDatabaseHas("project_user", db.Values{"project_id": project.ID, "user_id": member.ID})
}

func TestTheOwnerCanRemoveAMemberButNotThemselves(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	path := projectPath(&project)

	client.ActingAs(&owner).Delete(fmt.Sprintf("%s/members/%d", path, member.ID)).AssertRedirect(path)
	client.AssertDatabaseMissing("project_user", db.Values{"project_id": project.ID, "user_id": member.ID})

	client.ActingAs(&owner).Delete(fmt.Sprintf("%s/members/%d", path, owner.ID)).AssertForbidden()
	client.AssertDatabaseHas("project_user", db.Values{"project_id": project.ID, "user_id": owner.ID})
}

func TestRemovingSomeoneOutsideTheProjectIsNotFound(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	stranger := client.Create(factories.User)

	client.ActingAs(&owner).Delete(fmt.Sprintf("%s/members/%d", projectPath(&project), stranger.ID)).AssertNotFound()
}
