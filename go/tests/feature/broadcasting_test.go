package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestChangingTheStatusBroadcastsToTheProject(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))

	client.ActingAs(&user).Patch(taskPath(&task), url.Values{"status": {"doing"}}).
		AssertRedirect(taskPath(&task))

	broadcasts.AssertBroadcastedTimes[events.TaskStatusChanged](1)
	broadcasts.AssertBroadcasted(func(_ events.TaskStatusChanged, b broadcasttest.Broadcast) bool {
		payload := b.Payload()

		return len(b.Channels) == 1 &&
			b.Channels[0] == broadcast.Private(fmt.Sprintf("projects.%d", project.ID)) &&
			b.Name == "TaskStatusChanged" &&
			b.Queued &&
			payload["task_id"] == float64(task.ID) &&
			payload["project_id"] == float64(project.ID) &&
			payload["status"] == "doing" &&
			len(payload) == 3
	})
}

func TestTheStatusBroadcastSkipsTheTabThatChangedIt(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))

	client.ActingAs(&user).WithHeader(broadcast.SocketHeader, "123.456").
		Patch(taskPath(&task), url.Values{"status": {"done"}}).
		AssertRedirect(taskPath(&task))

	broadcasts.AssertBroadcasted(func(_ events.TaskStatusChanged, b broadcasttest.Broadcast) bool {
		return b.Socket == "123.456"
	})
}

func TestEditsThatKeepTheStatusBroadcastNothing(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user), func(task *models.Task) {
		task.Status = models.StatusDoing
	})

	client.ActingAs(&user).Patch(taskPath(&task), url.Values{"title": {"Renamed"}}).
		AssertRedirect(taskPath(&task))
	client.ActingAs(&user).Patch(taskPath(&task), url.Values{"status": {"doing"}}).
		AssertRedirect(taskPath(&task))

	broadcasts.AssertNotBroadcasted[events.TaskStatusChanged]()
}

func TestChangingTheStatusThroughTheAPIBroadcastsIt(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))
	token := apiToken(t, client, &user)

	client.WithToken(token).PatchJSON(apiTaskPath(&task), map[string]any{"status": "done"}).AssertOK()

	broadcasts.AssertBroadcasted(func(e events.TaskStatusChanged, b broadcasttest.Broadcast) bool {
		return e.TaskID == task.ID && e.Status == models.StatusDone && b.Socket == ""
	})
}

func TestOnlyMembersCanListenToAProject(t *testing.T) {
	// Only a Reverb connection signs subscriptions; it needn't be running.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test-app",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	outsider := client.Create(factories.User)
	channel := fmt.Sprintf("private-projects.%d", project.ID)

	subscribe := func(c *laraveltest.Client, channel string) *webtest.Response {
		return c.Post("/broadcasting/auth", url.Values{"socket_id": {"123.456"}, "channel_name": {channel}})
	}

	subscribe(client.ActingAs(&owner), channel).AssertOK().AssertJSONStructure(map[string]any{"auth": nil})
	subscribe(client.ActingAs(&member), channel).AssertOK()
	subscribe(client.ActingAs(&outsider), channel).AssertForbidden()
	subscribe(client, channel).AssertForbidden()
	subscribe(client.ActingAs(&owner), "private-projects.999999").AssertForbidden()
}

func TestTheTaskPagesReloadWhenAStatusChanges(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))
	listener := map[string]any{
		"channel": map[string]any{"name": fmt.Sprintf("projects.%d", project.ID), "type": "private"},
		"events":  []any{"TaskStatusChanged"},
	}

	for path, prop := range map[string]string{tasksPath(&project): "tasks", taskPath(&task): "task"} {
		client.ActingAs(&user).Get(path).Reload().
			AssertOK().
			AssertJSONPath("liveProps."+prop+".listeners", []any{listener})
	}
}
