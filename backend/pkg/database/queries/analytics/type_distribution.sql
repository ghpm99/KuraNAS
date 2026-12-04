SELECT
	CASE
		WHEN lower(COALESCE(format, '')) = ANY($1::text[]) THEN 'video'
		WHEN lower(COALESCE(format, '')) = ANY($2::text[]) THEN 'image'
		WHEN lower(COALESCE(format, '')) = ANY($3::text[]) THEN 'audio'
		WHEN lower(COALESCE(format, '')) = ANY($4::text[]) THEN 'document'
		ELSE 'other'
	END AS category,
	COUNT(*) AS total_count,
	COALESCE(SUM(size), 0) AS total_bytes
FROM home_file
WHERE type = 2
	AND deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE home_file.path = disabled_root.root_path OR home_file.path ^@ disabled_root.descendant_prefix)
GROUP BY category
ORDER BY total_bytes DESC;
