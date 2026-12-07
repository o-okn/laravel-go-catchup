package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMembersCanCommentOnATask(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	task := client.Create(taskIn(&project, &owner))

	client.ActingAs(&member).Post(commentsPath(&task), url.Values{"body": {"Looks good to me."}}).
		AssertRedirect(taskPath(&task))

	client.AssertDatabaseHas("comments", db.Values{"task_id": task.ID, "user_id": member.ID, "body": "Looks good to me."})
	client.ActingAs(&owner).Get(taskPath(&task)).
		AssertOK().
		AssertInertia("tasks/Show").
		AssertProp("task.comments.0.body", "Looks good to me.").
		AssertProp("task.comments.0.user.name", member.Name)
}

func TestACommentNeedsABody(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))

	client.ActingAs(&user).From(taskPath(&task)).
		Post(commentsPath(&task), url.Values{"body": {"  "}}).
		AssertRedirectBackWithErrors("body")

	client.AssertDatabaseCount("comments", 0)
}

func TestTheTaskPageListsCommentsOldestFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))
	first := client.Create(commentOn(&task, &user))
	second := client.Create(commentOn(&task, &user))

	client.ActingAs(&user).Get(taskPath(&task)).
		AssertProp("task.comments.0.id", first.ID).
		AssertProp("task.comments.1.id", second.ID)
}

func TestOnlyTheAuthorCanDeleteAComment(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	author := client.Create(factories.User)
	addMember(t, client, &project, &author)
	task := client.Create(taskIn(&project, &owner))
	comment := client.Create(commentOn(&task, &author))

	client.ActingAs(&owner).Delete(commentPath(&task, &comment)).AssertForbidden()
	client.AssertModelExists(&comment)

	client.ActingAs(&author).Delete(commentPath(&task, &comment)).AssertRedirect(taskPath(&task))
	client.AssertModelMissing(&comment)
}

func TestOutsidersCannotComment(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	task := client.Create(taskIn(&project, nil))
	outsider := client.Create(factories.User)
	comment := client.Create(commentOn(&task, &outsider))

	client.ActingAs(&outsider).Post(commentsPath(&task), url.Values{"body": {"Sneaky"}}).AssertNotFound()
	client.ActingAs(&outsider).Delete(commentPath(&task, &comment)).AssertNotFound()

	client.AssertModelExists(&comment)
	client.AssertDatabaseMissing("comments", db.Values{"body": "Sneaky"})
}

func TestACommentCannotBeDeletedThroughAnotherTask(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))
	other := client.Create(taskIn(&project, &user))
	comment := client.Create(commentOn(&other, &user))

	client.ActingAs(&user).Delete(commentPath(&task, &comment)).AssertNotFound()

	client.AssertModelExists(&comment)
}

func commentOn(task *models.Task, user *models.User) *factory.Factory[models.Comment] {
	return factories.Comment.For("task", task).For("user", user)
}

func commentsPath(task *models.Task) string {
	return taskPath(task) + "/comments"
}

func commentPath(task *models.Task, comment *models.Comment) string {
	return fmt.Sprintf("%s/%d", commentsPath(task), comment.ID)
}
