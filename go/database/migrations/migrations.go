package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_08_000001_create_projects_table", Run: createProjectsTable},
	{Name: "2026_12_08_000002_create_project_user_table", Run: createProjectUserTable},
	{Name: "2026_12_08_000003_create_tasks_table", Run: createTasksTable},
	{Name: "2026_12_08_000004_create_comments_table", Run: createCommentsTable},
	{Name: "2026_12_08_000005_create_tags_table", Run: createTagsTable},
	{Name: "2026_12_08_000006_create_tag_task_table", Run: createTagTaskTable},
	{Name: "2026_12_08_000007_create_attachments_table", Run: createAttachmentsTable},
	{Name: "2026_12_08_000008_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_08_000009_create_workflow_tables", Run: createWorkflowTables},
	{Name: "2026_12_08_000010_add_completed_at_to_tasks_table", Run: addCompletedAtToTasksTable},
}
