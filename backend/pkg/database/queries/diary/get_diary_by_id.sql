SELECT
	id,
	NAME,
	description,
	start_time,
	end_time
FROM
	activity_diary
WHERE
	id = $1;