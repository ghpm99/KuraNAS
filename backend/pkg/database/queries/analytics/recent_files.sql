SELECT
	id,
	name,
	path,
	parent_path,
	size,
	format,
	created_at,
	updated_at
FROM home_file
WHERE type = 2
	AND deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE home_file.path = disabled_root.root_path OR home_file.path ^@ disabled_root.descendant_prefix)
	AND path !~ '[\\/]\.(takeout_uploads|files-uploads|uploads)[\\/]'
	AND path !~ '[\\/](\.takeout-[^\\/]*\.part|\.[^\\/]*\.kuranas-part)$'
ORDER BY GREATEST(created_at, updated_at) DESC, id DESC
LIMIT $1;
