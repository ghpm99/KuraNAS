SELECT
	COALESCE(SUM(size) FILTER (WHERE physical_path IS NULL), 0) AS hot_bytes,
	COALESCE(SUM(size) FILTER (WHERE physical_path IS NOT NULL), 0) AS cold_bytes
FROM home_file
WHERE type = 2
	AND deleted_at IS NULL
	AND path !~ '[\\/]\.(takeout_uploads|files-uploads|uploads)[\\/]'
	AND path !~ '[\\/](\.takeout-[^\\/]*\.part|\.[^\\/]*\.kuranas-part)$'
	AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE home_file.path = disabled_root.root_path OR home_file.path ^@ disabled_root.descendant_prefix);
