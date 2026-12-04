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
    AND NOT (hf.format = ANY($6))
    AND kuranas_fold(hf.name) LIKE kuranas_fold($1)
    AND kuranas_fold(hf.name) LIKE ALL (kuranas_fold_terms($2::text[]))
ORDER BY
    CASE
        WHEN kuranas_fold(hf.name) = kuranas_fold($3) THEN 0
        WHEN kuranas_fold(hf.name) LIKE kuranas_fold($4) THEN 1
        WHEN kuranas_fold(hf.name) LIKE kuranas_fold($5) THEN 2
        ELSE 3
    END,
    hf.starred DESC,
    hf.updated_at DESC,
    hf.name ASC
LIMIT
    $7;
