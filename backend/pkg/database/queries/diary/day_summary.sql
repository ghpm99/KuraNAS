WITH
    clipped_activities AS (
        SELECT
            name,
            start_time,
            FLOOR(
                EXTRACT(
                    EPOCH
                    FROM
                        LEAST(COALESCE(end_time, $3::timestamp), $2::timestamp) - GREATEST(start_time, $1::timestamp)
                )
            )::BIGINT AS duration_seconds
        FROM
            activity_diary
        WHERE
            start_time < $2::timestamp
            AND COALESCE(end_time, $3::timestamp) > $1::timestamp
    ),
    activities_by_name AS (
        SELECT
            (ARRAY_AGG(name ORDER BY start_time DESC))[1] AS name,
            SUM(duration_seconds)::BIGINT AS duration_seconds,
            COUNT(*) AS occurrences
        FROM
            clipped_activities
        GROUP BY
            LOWER(TRIM(name))
    ),
    longest_activity AS (
        SELECT
            name,
            duration_seconds
        FROM
            clipped_activities
        ORDER BY
            duration_seconds DESC,
            start_time DESC
        LIMIT
            1
    )
SELECT
    activities_by_name.name,
    activities_by_name.duration_seconds,
    activities_by_name.occurrences,
    SUM(activities_by_name.occurrences) OVER () AS total_activities,
    SUM(activities_by_name.duration_seconds) OVER () AS total_time_spent_seconds,
    longest_activity.name AS longest_activity_name,
    longest_activity.duration_seconds AS longest_activity_duration_seconds
FROM
    activities_by_name
    CROSS JOIN longest_activity
ORDER BY
    activities_by_name.duration_seconds DESC,
    activities_by_name.name;
