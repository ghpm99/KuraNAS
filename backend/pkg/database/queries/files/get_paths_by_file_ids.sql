SELECT
    hf.id,
    hf.path
FROM
    home_file hf
WHERE
    hf.id = ANY ($1::int[])
    AND hf.deleted_at IS NULL;
