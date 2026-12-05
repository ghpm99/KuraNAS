SELECT id, path, label, enabled, last_scan_at, imported_count, created_at, updated_at
FROM watch_folders
WHERE id = $1;
