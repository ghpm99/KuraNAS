WITH selected_item AS (
    SELECT path, type
    FROM home_file
    WHERE id = ANY($1::int[])
      AND deleted_at IS NULL
)
SELECT
    (SELECT COUNT(*) FROM selected_item) AS found_item_count,
    COUNT(hf.id) AS file_count,
    COALESCE(SUM(hf.size), 0) AS total_size_bytes
FROM home_file hf
WHERE hf.deleted_at IS NULL
  AND hf.type = $2
  AND EXISTS (
      SELECT 1
      FROM selected_item si
      WHERE hf.path = si.path
         OR (si.type = $3 AND hf.path ^@ (si.path || $4))
  );
