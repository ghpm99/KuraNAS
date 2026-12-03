SELECT
	id,
	NAME,
	description,
	start_time,
	end_time
FROM
	activity_diary
WHERE
	id <> $1
	AND start_time < $3
	AND COALESCE(end_time, $4) > $2
ORDER BY
	start_time
LIMIT
	1;
