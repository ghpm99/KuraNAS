SELECT
	id,
	NAME,
	description,
	start_time,
	end_time
FROM
	activity_diary
WHERE
	1 = 1
	AND (
		$1
		OR id = $2
	)
	AND (
		$3
		OR NAME ILIKE '%' || $4 || '%'
	)
	AND (
		$5
		OR description ILIKE '%' || $6 || '%'
	)
	AND (
		$7
		OR start_time = $8
	)
	AND (
		$9
		OR end_time = $10
	)
	AND (
		$11
		OR (
			start_time BETWEEN $12 AND $13
			OR end_time BETWEEN $12 AND $13
			OR end_time IS NULL
		)
	)
	AND (
		$16
		OR start_time >= $17
	)
	AND (
		$18
		OR start_time < $19
	)
ORDER BY
	start_time DESC,
	id DESC
LIMIT
	$14
OFFSET
	$15;