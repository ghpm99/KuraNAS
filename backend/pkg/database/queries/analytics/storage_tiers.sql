SELECT
	COALESCE(SUM(size) FILTER (WHERE physical_path IS NULL), 0) AS hot_bytes,
	COALESCE(SUM(size) FILTER (WHERE physical_path IS NOT NULL), 0) AS cold_bytes
FROM home_file
WHERE type = 2
	AND deleted_at IS NULL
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
