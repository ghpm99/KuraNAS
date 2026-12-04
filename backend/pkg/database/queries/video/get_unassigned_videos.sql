SELECT
    hf.id,
    hf.name,
    hf.path,
    hf.parent_path,
    hf.format,
    hf.size,
    hf.created_at,
    hf.updated_at,
    COALESCE(hf.starred, FALSE)
FROM home_file hf
WHERE hf.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
  AND hf.format = ANY($1)
  AND NOT EXISTS (
      SELECT 1 FROM video_playlist_item vpi WHERE vpi.video_id = hf.id
  )
ORDER BY hf.updated_at DESC, hf.id DESC
LIMIT $2;
