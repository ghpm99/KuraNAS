SELECT
	COALESCE(SUM(CASE WHEN type = 2 THEN size ELSE 0 END), 0) AS used_bytes,
	COALESCE(SUM(CASE WHEN type = 2 AND created_at >= NOW() - $1::interval THEN size ELSE 0 END), 0) AS growth_bytes,
	COALESCE(SUM(CASE WHEN type = 2 AND created_at >= NOW() - $1::interval THEN 1 ELSE 0 END), 0) AS files_added,
	COALESCE(SUM(CASE WHEN type = 2 THEN 1 ELSE 0 END), 0) AS files_total,
	COALESCE(SUM(CASE WHEN type = 1 THEN 1 ELSE 0 END), 0) AS folders_total
FROM home_file
WHERE deleted_at IS NULL
	AND path !~ '[\\/]\.(takeout_uploads|files-uploads|uploads)[\\/]'
	AND path !~ '[\\/](\.takeout-[^\\/]*\.part|\.[^\\/]*\.kuranas-part)$'
	AND NOT EXISTS (
		SELECT 1
		FROM storage_root disabled_root
		WHERE NOT disabled_root.enabled
			AND (
				home_file.path = disabled_root.path
				OR left(home_file.path, length(disabled_root.path) + 1) IN (disabled_root.path || '/', disabled_root.path || '\')
			)
	);
