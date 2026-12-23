package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_11_054935_create_tasks_table", Run: createTasksTable},
	{Name: "2026_12_11_153025_add_api_token_to_users_table", Run: addApiTokenToUsersTable},
	{Name: "2026_12_22_025434_create_item_table", Run: createItemTable},
}
