package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Body: fake.Paragraph()}
}).For("task", Task).For("user", User)
