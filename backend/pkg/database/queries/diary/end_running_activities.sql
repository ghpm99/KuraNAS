UPDATE activity_diary
SET
    end_time = $1
WHERE
    end_time IS NULL
RETURNING
    id,
    name,
    description,
    start_time,
    end_time;
