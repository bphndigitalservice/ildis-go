package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_01_000000_replace_legacy_rbac_tables", Run: replaceLegacyRBACTables},
	{Name: "2026_12_20_000001_create_rbac_tables", Run: createRBACTables},
	{Name: "2026_12_20_000002_create_reference_tables", Run: createReferenceTables},
	{Name: "2026_12_20_000003_create_documents_tables", Run: createDocumentsTables},
	{Name: "2026_12_20_000004_create_cms_and_analytics_tables", Run: createCMSAndAnalyticsTables},
	{Name: "2026_12_25_185832_drop_guestbook_entries_table", Run: dropGuestbookEntriesTable},
	{Name: "2026_12_26_041104_drop_legacy_yii_rbac_tables", Run: dropLegacyYiiRbacTables},
	{Name: "2026_12_27_095000_add_document_group_to_document_types", Run: addDocumentGroupToDocumentTypes},
	{Name: "2026_12_27_210000_update_document_relations_for_context_and_types", Run: updateDocumentRelationsForContextAndTypes},
	{Name: "2026_12_27_223500_backfill_institution_initiator", Run: backfillInstitutionInitiator},
	{Name: "2026_12_27_231800_remap_document_types_to_jdihn", Run: remapDocumentTypesToJdihn},
}
