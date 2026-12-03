SELECT
	name
FROM
	(
		SELECT DISTINCT ON (LOWER(TRIM(name)))
			name,
			start_time
		FROM
			activity_diary
		WHERE
			$1 = ''
			OR name ILIKE '%' || $1 || '%' ESCAPE '\'
		ORDER BY
			LOWER(TRIM(name)),
			start_time DESC
	) AS latest_spelling_by_name
ORDER BY
	start_time DESC
LIMIT
	$2;
