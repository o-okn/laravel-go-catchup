package feature_test

import (
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestProjectFactoryMakesTheOwnerAMember(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)

	loaded, err := model.Query[models.Project]().With("owner", "members").Find(client.Context(), project.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Owner == nil || loaded.Owner.ID != project.OwnerID {
		t.Fatalf("owner = %v, want user %d", loaded.Owner, project.OwnerID)
	}
	if len(loaded.Members) != 1 {
		t.Fatalf("got %d members, want 1", len(loaded.Members))
	}
	if loaded.Members[0].ID != project.OwnerID || loaded.Members[0].Join.Role != models.RoleOwner {
		t.Errorf("member = %d as %q, want %d as owner", loaded.Members[0].ID, loaded.Members[0].Join.Role, project.OwnerID)
	}
}

func TestProjectMembersCarryTheirRole(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	member := client.Create(factories.User)

	if err := model.AttachWith(client.Context(), &project, "members", map[int64]db.Values{
		member.ID: {"role": models.RoleMember},
	}); err != nil {
		t.Fatal(err)
	}

	joined, err := model.Related[models.ProjectMember](&project, "members").Find(client.Context(), member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if joined.Join.Role != models.RoleMember {
		t.Errorf("role = %q, want member", joined.Join.Role)
	}

	projects, err := model.Related[models.Project](&member, "projects").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].ID != project.ID {
		t.Errorf("member's projects = %v, want only project %d", model.Keys(projects), project.ID)
	}
}

func TestTaskRelationshipsLoadWithEagerLoading(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	tag := client.Create(factories.Tag.For("project", project))
	task := client.Create(factories.Task.For("project", project).For("creator", user).Attach("tags", tag), func(task *models.Task) {
		task.AssigneeID = &user.ID
	})
	client.CreateMany(2, factories.Comment.For("task", task).For("user", user))

	found, err := model.Find[models.Task](client.Context(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if found.Project != nil || found.Comments != nil {
		t.Fatal("a query without With should leave relationships empty")
	}

	loaded, err := model.Query[models.Task]().
		With("project", "assignee", "creator", "comments.user", "tags").
		Find(client.Context(), task.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Project.ID != project.ID {
		t.Errorf("project = %d, want %d", loaded.Project.ID, project.ID)
	}
	if loaded.Assignee.ID != user.ID || loaded.Creator.ID != user.ID {
		t.Errorf("assignee %d, creator %d, want both %d", loaded.Assignee.ID, loaded.Creator.ID, user.ID)
	}
	if len(loaded.Comments) != 2 || loaded.Comments[0].User.ID != user.ID {
		t.Errorf("got %d comments, want 2 by user %d", len(loaded.Comments), user.ID)
	}
	if len(loaded.Tags) != 1 || loaded.Tags[0].ID != tag.ID {
		t.Errorf("tags = %v, want only tag %d", model.Keys(loaded.Tags), tag.ID)
	}
}

func TestTaskDefaultsComeFromTheDatabase(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task, func(task *models.Task) {
		task.Priority = 0
		task.AssigneeID = nil
	})

	if task.Status != models.StatusTodo {
		t.Errorf("status = %q, want todo", task.Status)
	}
	if task.Priority != models.PriorityMedium {
		t.Errorf("priority = %d, want medium", task.Priority)
	}

	loaded, err := model.Query[models.Task]().With("assignee").Find(client.Context(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Assignee != nil {
		t.Errorf("assignee = %v, want nil for an unassigned task", loaded.Assignee)
	}
}

func TestIncompleteAndOverdueScopes(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	tasks := factories.Task.For("project", project).Recycle(project)

	todo := client.Create(tasks)
	doing := client.Create(tasks.State(factories.Doing))
	client.Create(tasks.State(factories.Done))
	overdue := client.Create(tasks.State(factories.Overdue))
	client.Create(tasks.State(factories.Overdue, factories.Done))
	client.Create(tasks.State(factories.WithoutDueDate))

	incomplete, err := model.Related[models.Task](&project, "tasks").Scope(models.IncompleteTasks).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if incomplete != 4 {
		t.Errorf("got %d incomplete tasks, want 4", incomplete)
	}

	late, err := model.Related[models.Task](&project, "tasks").Scope(models.OverdueTasks).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(late) != 1 || late[0].ID != overdue.ID {
		t.Errorf("overdue = %v, want only task %d", model.Keys(late), overdue.ID)
	}

	client.Travel(30 * 24 * time.Hour)

	late, err = model.Related[models.Task](&project, "tasks").Scope(models.OverdueTasks).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{todo.ID, doing.ID, overdue.ID}
	if got := taskIDs(late); !slices.Equal(got, want) {
		t.Errorf("overdue a month later = %v, want %v", got, want)
	}
}

func TestTrashedTasksLeaveRelationshipsButStayInTheTable(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	tag := client.Create(factories.Tag.For("project", project))
	tasks := factories.Task.For("project", project).Recycle(project).Attach("tags", tag)
	kept := client.Create(tasks)
	trashed := client.Create(tasks)

	if err := actions.TrashTask(client.Context(), &trashed); err != nil {
		t.Fatal(err)
	}
	if !trashed.IsTrashed() {
		t.Fatal("TrashTask should set deleted_at on the struct")
	}
	client.AssertModelExists(&trashed)

	loaded, err := model.Query[models.Project]().With("tasks").Find(client.Context(), project.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Tasks) != 1 || loaded.Tasks[0].ID != kept.ID {
		t.Errorf("project tasks = %v, want only task %d", model.Keys(loaded.Tasks), kept.ID)
	}

	tagged, err := model.Related[models.Task](&tag, "tasks").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if tagged != 1 {
		t.Errorf("tag has %d tasks, want 1", tagged)
	}

	inTrash, err := model.Query[models.Task]().Scope(models.TrashedTasks).Pluck[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	if len(inTrash) != 1 || inTrash[0] != trashed.ID {
		t.Errorf("trashed = %v, want only %d", inTrash, trashed.ID)
	}

	if err := actions.RestoreTask(client.Context(), &trashed); err != nil {
		t.Fatal(err)
	}
	count, err := model.Related[models.Task](&project, "tasks").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("project has %d tasks after restoring, want 2", count)
	}
}

func TestTagsBelongToOneProject(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project.Has("tags", 2, factories.Tag))
	client.Create(factories.Tag)

	tags, err := model.Related[models.Tag](&project, "tags").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Errorf("project has %d tags, want 2", len(tags))
	}
}

func TestSeedersBuildProjectsForTheTestUser(t *testing.T) {
	client := tests.New(t)
	client.Seed()

	user, err := model.Query[models.User]().
		WhereEq("email", "test@example.com").
		With("projects").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(user.Projects) != 2 {
		t.Fatalf("test user has %d projects, want 2", len(user.Projects))
	}

	projects, err := model.Query[models.Project]().
		WithCount("tasks").
		With("members", "tags").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, project := range projects {
		if len(project.Members) != 4 || len(project.Tags) != 3 || *project.TasksCount != 12 {
			t.Errorf("project %d has %d members, %d tags, and %d tasks, want 4, 3, and 12",
				project.ID, len(project.Members), len(project.Tags), *project.TasksCount)
		}
	}

	overdue, err := model.Query[models.Task]().Scope(models.OverdueTasks).Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !overdue {
		t.Error("seeded tasks should include an overdue task")
	}
}

func taskIDs(tasks []models.Task) []int64 {
	ids := make([]int64, len(tasks))
	for i, task := range tasks {
		ids[i] = task.ID
	}

	return ids
}
