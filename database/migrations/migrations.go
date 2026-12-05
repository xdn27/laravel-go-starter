package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_000000_create_permission_tables", Run: createPermissionTables},
	{Name: "2026_12_05_000001_create_activities_table", Run: createActivitiesTable},
	{Name: "2026_12_05_000002_add_suspended_at_to_users_table", Run: addSuspendedAtToUsersTable},
	{Name: "2026_12_05_000003_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_05_000004_add_two_factor_columns_to_users_table", Run: addTwoFactorColumnsToUsersTable},
	{Name: "2026_12_05_000005_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_05_000006_add_avatar_path_to_users_table", Run: addAvatarPathToUsersTable},
	{Name: "2026_12_05_000007_create_features_table", Run: createFeaturesTable},
	{Name: "2026_12_05_000008_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
}
