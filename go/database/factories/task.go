package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// Task makes a todo task, due within two weeks, in a project of its own.
var Task = factory.New(func(fake *factory.Faker) models.Task {
	return models.Task{
		Title:    fake.Sentence(),
		Body:     new(fake.Paragraph()),
		Priority: fake.Pick(models.PriorityLow, models.PriorityMedium, models.PriorityHigh),
		DueAt:    new(fake.Future(14 * 24 * time.Hour)),
	}
}).For("project", Project).For("creator", User)

func Doing(_ *factory.Faker, task *models.Task) {
	task.Status = models.StatusDoing
}

func Done(_ *factory.Faker, task *models.Task) {
	task.Status = models.StatusDone
}

func Overdue(fake *factory.Faker, task *models.Task) {
	task.DueAt = new(fake.Past(7 * 24 * time.Hour))
}

func WithoutDueDate(_ *factory.Faker, task *models.Task) {
	task.DueAt = nil
}

func Trashed(fake *factory.Faker, task *models.Task) {
	task.DeletedAt = new(fake.Now())
}
