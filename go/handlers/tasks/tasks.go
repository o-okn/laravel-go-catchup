package tasks

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

const perPage = 15

type TaskFilters struct {
	Status   models.TaskStatus `json:"status"`
	Assignee *int64            `json:"assignee"`
	Overdue  bool              `json:"overdue"`
	Sort     string            `json:"sort"`
}

func (f *TaskFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.StatusTodo, models.StatusDoing, models.StatusDone)),
		rule.Field(&f.Sort, rule.In("due_at", "priority")),
	)
}

type NewTask struct {
	Title      string            `json:"title"`
	Body       *string           `json:"body"`
	Status     models.TaskStatus `json:"status"`
	Priority   models.Priority   `json:"priority"`
	DueAt      *date.Date        `json:"due_at"`
	AssigneeID *int64            `json:"assignee_id"`
}

func (f *NewTask) Rules(r *web.Request) (validation.Rules, error) {
	members, err := memberRule(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Max(10000)),
		rule.Field(&f.Status, rule.In(models.StatusTodo, models.StatusDoing, models.StatusDone)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.PriorityLow, models.PriorityMedium, models.PriorityHigh)),
		rule.Field(&f.AssigneeID, members),
	), nil
}

// Task builds the task to store in the project, created by creatorID.
func (f *NewTask) Task(projectID, creatorID int64) models.Task {
	return models.Task{
		ProjectID:  projectID,
		Title:      f.Title,
		Body:       f.Body,
		Status:     f.Status,
		Priority:   f.Priority,
		DueAt:      endOfDay(f.DueAt),
		AssigneeID: f.AssigneeID,
		CreatorID:  creatorID,
	}
}

// TaskChanges is a partial update: the edit form sends every field, while the
// status buttons send only status...
type TaskChanges struct {
	Title      validation.Sometimes[string]            `json:"title"`
	Body       validation.Sometimes[*string]           `json:"body"`
	Status     validation.Sometimes[models.TaskStatus] `json:"status"`
	Priority   validation.Sometimes[models.Priority]   `json:"priority"`
	DueAt      validation.Sometimes[*date.Date]        `json:"due_at"`
	AssigneeID validation.Sometimes[*int64]            `json:"assignee_id"`
}

func (f *TaskChanges) Rules(r *web.Request) (validation.Rules, error) {
	members, err := memberRule(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Max(10000)),
		rule.Field(&f.Status, rule.Required, rule.In(models.StatusTodo, models.StatusDoing, models.StatusDone)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.PriorityLow, models.PriorityMedium, models.PriorityHigh)),
		rule.Field(&f.AssigneeID, members),
	), nil
}

// Values holds only the fields the request sent, for model.Update.
func (f *TaskChanges) Values() db.Values {
	values := db.Values{
		"title":       f.Title,
		"body":        f.Body,
		"status":      f.Status,
		"priority":    f.Priority,
		"assignee_id": f.AssigneeID,
	}
	if due, ok := f.DueAt.Get(); ok {
		values["due_at"] = endOfDay(due)
	}

	return values
}

func Index(r *web.Request) *web.Response {
	project, err := viewableProject(r)
	if err != nil {
		return web.Fail(err)
	}

	var filters TaskFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	tasks, err := model.Related[models.Task](&project, "tasks").
		With("assignee").
		WithQuery("tags", tagsByName).
		WithCount("comments").
		When(filters.Status != "", func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereEq("status", filters.Status)
		}).
		When(filters.Assignee != nil, func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereEq("assignee_id", *filters.Assignee)
		}).
		When(filters.Overdue, func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.Scope(models.OverdueTasks)
		}).
		Scope(sortedBy(filters.Sort)).
		Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	members, err := membersOf(r, &project)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("tasks/Index", inertia.Props{
		"project": project,
		"tasks":   inertia.Live(tasks.WithQueryString(), events.TaskStatusChanged{ProjectID: project.ID}),
		"members": members,
		"filters": filters,
	})
}

func Create(r *web.Request) *web.Response {
	project, err := viewableProject(r)
	if err != nil {
		return web.Fail(err)
	}

	members, err := membersOf(r, &project)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("tasks/Create", inertia.Props{"project": project, "members": members})
}

func Store(r *web.Request) *web.Response {
	project, err := viewableProject(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewTask]()
	if err != nil {
		return web.Fail(err)
	}

	task := form.Task(project.ID, models.CurrentUser(r).ID)
	if err := actions.CreateTask(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Task created.")

	return web.RedirectRoute("projects.tasks.show", "project", &project, "task", &task)
}

func Show(r *web.Request) *web.Response {
	project, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &task, "assignee", "creator"); err != nil {
		return web.Fail(err)
	}

	if err := model.LoadQuery(r, &task, "tags", tagsByName); err != nil {
		return web.Fail(err)
	}

	if err := model.LoadQuery(r, &task, "comments", oldestFirst); err != nil {
		return web.Fail(err)
	}

	if err := model.LoadQuery(r, &task, "attachments", oldestUploadsFirst); err != nil {
		return web.Fail(err)
	}

	projectTags, err := model.Related[models.Tag](&project, "tags").Scope(tagsByName).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("tasks/Show", inertia.Props{
		"project": project,
		"task":    inertia.Live(task, events.TaskStatusChanged{ProjectID: project.ID}),
		"tags":    projectTags,
	})
}

func Edit(r *web.Request) *web.Response {
	project, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	members, err := membersOf(r, &project)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("tasks/Edit", inertia.Props{"project": project, "task": task, "members": members})
}

func Update(r *web.Request) *web.Response {
	project, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TaskChanges]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateTask(r, &task, form.Values()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Task updated.")

	return web.RedirectRoute("projects.tasks.show", "project", &project, "task", &task)
}

func Destroy(r *web.Request) *web.Response {
	project, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.TrashTask(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Task deleted.")

	return web.RedirectRoute("projects.tasks.index", "project", &project)
}

// viewableProject finds the route's project; any member may work on its tasks...
func viewableProject(r *web.Request) (models.Project, error) {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return project, err
	}

	return project, auth.Authorize(r, models.ViewProject(&project))
}

// viewableTask authorizes the project before looking up the task, so an
// outsider gets the same 404 whether or not the task exists...
func viewableTask(r *web.Request) (models.Project, models.Task, error) {
	project, err := viewableProject(r)
	if err != nil {
		return project, models.Task{}, err
	}

	task, err := model.Related[models.Task](&project, "tasks").FromRoute(r, "task")

	return project, task, err
}

func membersOf(r *web.Request, project *models.Project) ([]models.ProjectMember, error) {
	return model.Related[models.ProjectMember](project, "members").OrderBy("name").OrderBy("id").Get(r)
}

func memberRule(r *web.Request) (rule.ExistsRule, error) {
	project, err := r.PathInt("project")
	if err != nil {
		return rule.ExistsRule{}, err
	}

	return rule.Exists("project_user", "user_id").
		Where("project_id", project).
		Message("The assignee must be a member of this project."), nil
}

func tagsByName(q *model.Builder[models.Tag]) *model.Builder[models.Tag] {
	return q.OrderBy("name").OrderBy("id")
}

func oldestFirst(q *model.Builder[models.Comment]) *model.Builder[models.Comment] {
	return q.With("user").OrderBy("created_at").OrderBy("id")
}

func oldestUploadsFirst(q *model.Builder[models.Attachment]) *model.Builder[models.Attachment] {
	return q.With("user").OrderBy("created_at").OrderBy("id")
}

func sortedBy(sort string) func(*model.Builder[models.Task]) *model.Builder[models.Task] {
	return func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
		switch sort {
		case "due_at":
			return q.OrderBy("due_at").OrderBy("id")
		case "priority":
			return q.OrderByDesc("priority").OrderBy("id")
		default:
			return q.OrderByDesc("id")
		}
	}
}

// endOfDay stores a due date as the last second of that day in UTC, so a task
// only becomes overdue once its day has passed...
func endOfDay(due *date.Date) *time.Time {
	if due == nil {
		return nil
	}

	return new(due.AddDays(1).In(time.UTC).Add(-time.Second))
}
