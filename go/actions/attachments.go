package actions

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// AttachFile stores the upload under a random name on the default disk and
// records it on the task. The client's file name is kept only for display and
// as the download name...
func AttachFile(ctx context.Context, task *models.Task, uploader *models.User, upload *web.Upload) (models.Attachment, error) {
	path, err := upload.Store(ctx, storage.From(ctx), "attachments")
	if err != nil {
		return models.Attachment{}, fmt.Errorf("store attachment: %w", err)
	}

	attachment := models.Attachment{
		TaskID:   task.ID,
		UserID:   &uploader.ID,
		Name:     upload.Name,
		Path:     path,
		MimeType: upload.ContentType(),
		Size:     upload.Size,
	}
	if err := model.Create(ctx, &attachment); err != nil {
		deleteFiles(ctx, []string{path})

		return attachment, err
	}

	return attachment, nil
}

// DeleteProject deletes the project, which takes its tasks (trashed ones too)
// and their attachment rows with it by cascade, then removes the files those
// rows pointed at. The database can't cascade into the disk, so the paths are
// read before the rows go...
func DeleteProject(ctx context.Context, project *models.Project) error {
	tasks := model.Query[models.Task]().WhereEq("project_id", project.ID).Select("id")

	paths, err := model.Query[models.Attachment]().WhereIn("task_id", tasks).Pluck[string](ctx, "path")
	if err != nil {
		return err
	}

	if err := model.Delete(ctx, project); err != nil {
		return err
	}

	deleteFiles(ctx, paths)

	return nil
}

// deleteFiles reports instead of failing: the rows are already gone, so a file
// left behind is clutter on the disk, not a broken attachment...
func deleteFiles(ctx context.Context, paths []string) {
	for _, path := range paths {
		if err := storage.Delete(ctx, path); err != nil {
			laravel.Report(ctx, fmt.Errorf("delete attachment file %s: %w", path, err))
		}
	}
}
