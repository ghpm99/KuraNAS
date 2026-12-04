SELECT hf.path, hf.physical_path
FROM home_file hf
WHERE hf.type = 2
  AND hf.deleted_at IS NULL
  AND hf.physical_path IS NOT NULL
  AND hf.physical_path <> '';
