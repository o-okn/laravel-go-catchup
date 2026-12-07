package feature_test

import (
	"bytes"
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMembersCanAttachAFileToATask(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	task := client.Create(taskIn(&project, &owner))

	client.ActingAs(&member).Upload(attachmentsPath(&task), nil, webtest.FakeImage("file", "diagram.png", 32, 32)).
		AssertRedirect(taskPath(&task))

	attachment := onlyAttachment(t, client)
	client.AssertDatabaseHas("attachments", db.Values{
		"task_id":   task.ID,
		"user_id":   member.ID,
		"name":      "diagram.png",
		"mime_type": "image/png",
	})
	client.Disk("local").AssertExists(attachment.Path)

	client.ActingAs(&owner).Get(taskPath(&task)).
		AssertOK().
		AssertProp("task.attachments.0.name", "diagram.png").
		AssertProp("task.attachments.0.user.name", member.Name).
		AssertPropMissing("task.attachments.0.path")
}

func TestPDFsCanBeAttached(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))

	client.ActingAs(&user).Upload(attachmentsPath(&task), nil, fakePDF("spec.pdf", 1024)).
		AssertRedirect(taskPath(&task))

	client.AssertDatabaseHas("attachments", db.Values{"name": "spec.pdf", "mime_type": "application/pdf", "size": 1024})
}

func TestOnlyImagesAndPDFsCanBeAttached(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))

	for _, file := range []webtest.File{
		{Field: "file", Name: "notes.txt", Content: []byte("plain text")},
		{Field: "file", Name: "logo.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)},
		{Field: "file", Name: "fake.pdf", Content: []byte("not really a pdf")},
	} {
		client.ActingAs(&user).From(taskPath(&task)).
			Upload(attachmentsPath(&task), nil, file).
			AssertRedirectBackWithErrors("file")
	}

	client.ActingAs(&user).From(taskPath(&task)).
		Upload(attachmentsPath(&task), nil).
		AssertRedirectBackWithErrors("file")

	client.AssertDatabaseCount("attachments", 0)
}

func TestAttachmentsAreAtMostTenMegabytes(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))

	client.ActingAs(&user).From(taskPath(&task)).
		Upload(attachmentsPath(&task), nil, fakePDF("large.pdf", 10<<20+1)).
		AssertRedirectBackWithErrors("file")
	client.AssertDatabaseCount("attachments", 0)

	client.ActingAs(&user).Upload(attachmentsPath(&task), nil, fakePDF("limit.pdf", 10<<20)).
		AssertRedirect(taskPath(&task))
	client.AssertDatabaseCount("attachments", 1)
}

func TestMembersCanDownloadAnAttachment(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	task := client.Create(taskIn(&project, &owner))

	client.ActingAs(&owner).Upload(attachmentsPath(&task), nil, fakePDF("minutes.pdf", 2048))
	attachment := onlyAttachment(t, client)

	client.ActingAs(&member).Get(attachmentPath(&task, &attachment)).
		AssertOK().
		AssertDownload("minutes.pdf").
		AssertHeader("Content-Type", "application/pdf")
}

func TestOutsidersCannotAttachOrDownload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	task := client.Create(taskIn(&project, &owner))
	outsider := client.Create(factories.User)

	client.ActingAs(&owner).Upload(attachmentsPath(&task), nil, fakePDF("secret.pdf", 1024))
	attachment := onlyAttachment(t, client)

	client.ActingAs(&outsider).Get(attachmentPath(&task, &attachment)).AssertNotFound()
	client.ActingAs(&outsider).Upload(attachmentsPath(&task), nil, fakePDF("intruder.pdf", 1024)).AssertNotFound()
	client.AssertDatabaseCount("attachments", 1)
}

func TestAnAttachmentIsOnlyFoundUnderItsOwnTask(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))
	other := client.Create(factories.Task)
	attachment := client.Create(factories.Attachment.For("task", other).Recycle(other).For("user", user))

	client.ActingAs(&user).Get(attachmentPath(&task, &attachment)).AssertNotFound()
}

func TestATrashedTaskKeepsItsAttachmentsOutOfReach(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))

	client.ActingAs(&user).Upload(attachmentsPath(&task), nil, fakePDF("draft.pdf", 1024))
	attachment := onlyAttachment(t, client)

	client.ActingAs(&user).Delete(taskPath(&task)).AssertRedirect(tasksPath(&project))
	task.DeletedAt = new(client.Now())

	client.ActingAs(&user).Get(attachmentPath(&task, &attachment)).AssertNotFound()
	client.AssertModelExists(&attachment)
	client.Disk("local").AssertExists(attachment.Path)

	if err := actions.RestoreTask(client.Context(), &task); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get(attachmentPath(&task, &attachment)).AssertOK()
}

func TestDeletingAProjectDeletesItsAttachmentFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	task := client.Create(taskIn(&project, &owner))
	trashed := client.Create(taskIn(&project, &owner))
	otherProject := client.Create(factories.Project.For("owner", owner))
	elsewhere := client.Create(taskIn(&otherProject, &owner))

	client.ActingAs(&owner).Upload(attachmentsPath(&task), nil, fakePDF("a.pdf", 1024))
	client.ActingAs(&owner).Upload(attachmentsPath(&trashed), nil, fakePDF("b.pdf", 1024))
	client.ActingAs(&owner).Upload(attachmentsPath(&elsewhere), nil, fakePDF("c.pdf", 1024))
	client.ActingAs(&owner).Delete(taskPath(&trashed))
	attachments := allAttachments(t, client)

	client.ActingAs(&owner).Delete(projectPath(&project)).AssertRedirect("/projects")

	client.Disk("local").
		AssertMissing(attachments[0].Path).
		AssertMissing(attachments[1].Path).
		AssertExists(attachments[2].Path)
	client.AssertDatabaseCount("attachments", 1)
	client.AssertDatabaseHas("attachments", db.Values{"task_id": elsewhere.ID})
}

func attachmentsPath(task *models.Task) string {
	return taskPath(task) + "/attachments"
}

func attachmentPath(task *models.Task, attachment *models.Attachment) string {
	return fmt.Sprintf("%s/%d", attachmentsPath(task), attachment.ID)
}

// fakePDF makes a file that content sniffing reads as a PDF, padded to size bytes...
func fakePDF(name string, size int) webtest.File {
	content := bytes.Repeat([]byte{' '}, size)
	copy(content, "%PDF-1.4\n")

	return webtest.File{Field: "file", Name: name, Content: content}
}

func onlyAttachment(t *testing.T, client *laraveltest.Client) models.Attachment {
	t.Helper()

	attachments := allAttachments(t, client)
	if len(attachments) != 1 {
		t.Fatalf("want 1 attachment, got %d", len(attachments))
	}

	return attachments[0]
}

func allAttachments(t *testing.T, client *laraveltest.Client) []models.Attachment {
	t.Helper()

	attachments, err := model.Query[models.Attachment]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return attachments
}
