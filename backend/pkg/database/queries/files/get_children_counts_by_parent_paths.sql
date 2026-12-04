SELECT
	hf.parent_path,
	COUNT(*)
FROM
	home_file hf
WHERE
	hf.parent_path = ANY($1)
	AND hf.path != hf.parent_path
	AND hf.deleted_at IS NULL
	AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
GROUP BY
	hf.parent_path;
