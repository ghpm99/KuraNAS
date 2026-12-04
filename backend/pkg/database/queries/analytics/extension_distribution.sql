SELECT
	COALESCE(NULLIF(lower(format), ''), '<none>') AS extension,
	COUNT(*) AS total_count,
	COALESCE(SUM(size), 0) AS total_bytes
FROM home_file
WHERE type = 2
	AND deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE home_file.path = disabled_root.root_path OR home_file.path ^@ disabled_root.descendant_prefix)
GROUP BY extension
ORDER BY total_bytes DESC
LIMIT $1;
