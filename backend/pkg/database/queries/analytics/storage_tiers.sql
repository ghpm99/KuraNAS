SELECT
	COALESCE(SUM(size) FILTER (WHERE physical_path IS NULL), 0) AS hot_bytes,
	COALESCE(SUM(size) FILTER (WHERE physical_path IS NOT NULL), 0) AS cold_bytes
FROM home_file
WHERE type = 2 AND deleted_at IS NULL;
