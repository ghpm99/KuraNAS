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
ORDER BY created_at DESC
LIMIT $1;
