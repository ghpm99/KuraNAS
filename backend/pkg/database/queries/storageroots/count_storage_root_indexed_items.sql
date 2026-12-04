-- Counts the active indexed files and folders under one storage root.
-- $1 = root path, $2 = root path + OS separator.
-- Literal prefix operator ^@, never LIKE (see mark_deleted_subtree.sql).
-- home_file.type: 1 = directory, 2 = file. The root's own row is not a folder of the root.
SELECT
    COUNT(*) FILTER (WHERE type = 2) AS files,
    COUNT(*) FILTER (WHERE type = 1 AND path <> $1) AS folders
FROM
    home_file
WHERE
    deleted_at IS NULL
    AND (
        path = $1
        OR path ^@ $2
    );
