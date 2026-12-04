SELECT
    hf.id,
    hf.name,
    hf.path,
    hf.parent_path,
    hf.format,
    hf.starred,
    hf.size,
    hf.updated_at,
    COALESCE(hf.physical_path, '') <> '' AS is_cold
FROM
    home_file hf
WHERE
    hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND hf.type = 2
    AND NOT (hf.format = ANY($3))
    AND kuranas_fold(hf.name) % kuranas_fold($1)
    AND similarity(kuranas_fold(hf.name), kuranas_fold($1)) > 0.3
ORDER BY
    similarity(kuranas_fold(hf.name), kuranas_fold($1)) DESC,
    hf.starred DESC,
    hf.name ASC
LIMIT
    $2;
