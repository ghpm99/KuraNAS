CREATE OR REPLACE VIEW disabled_storage_root_prefix AS
SELECT
    storage_root.path AS root_path,
    separator_prefix.descendant_prefix
FROM
    storage_root
    CROSS JOIN LATERAL unnest(ARRAY[storage_root.path || '/', storage_root.path || '\']) AS separator_prefix(descendant_prefix)
WHERE
    NOT storage_root.enabled;
