WITH grouped AS (
	SELECT
		checksum,
		MIN(size) AS item_size,
		COUNT(*) AS copies
	FROM home_file
	WHERE type = 2
		AND lower(format) = ANY($1)
		AND deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE home_file.path = disabled_root.root_path OR home_file.path ^@ disabled_root.descendant_prefix)
		AND checksum IS NOT NULL
		AND checksum <> ''
	GROUP BY checksum
	HAVING COUNT(*) > 1
)
SELECT
	COUNT(*) AS groups_total,
	COALESCE(SUM(copies), 0) AS files_total,
	COALESCE(SUM((copies - 1) * item_size), 0) AS reclaimable_bytes
FROM grouped;
