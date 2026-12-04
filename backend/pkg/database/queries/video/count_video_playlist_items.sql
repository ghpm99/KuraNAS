SELECT COUNT(*)
FROM video_playlist_item vpi
JOIN home_file hf ON hf.id = vpi.video_id
WHERE vpi.playlist_id = $1
  AND hf.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix);
