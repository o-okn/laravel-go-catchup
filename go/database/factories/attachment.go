package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Attachment records a PDF on the task without writing a file; tests that
// download it put the file on a fake disk themselves.
var Attachment = factory.New(func(fake *factory.Faker) models.Attachment {
	return models.Attachment{
		Name:     fake.Slug() + ".pdf",
		Path:     "attachments/" + fake.ULID() + ".pdf",
		MimeType: "application/pdf",
		Size:     int64(fake.Number(1, 10*1024*1024)),
	}
}).For("task", Task).For("user", User)
