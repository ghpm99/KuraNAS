WITH days AS (
	SELECT generate_series(
		date_trunc('day', NOW() - $1::interval),
		date_trunc('day', NOW()),
		'1 day'::interval
	) AS day
)
SELECT
	day::date,
	COALESCE((
		SELECT SUM(hf.size)
		FROM home_file hf
		WHERE hf.type = 2
			AND hf.created_at <= (day + '1 day'::interval)
			AND (hf.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix) OR hf.deleted_at > day)
	), 0) AS used_bytes
FROM days
ORDER BY day;
