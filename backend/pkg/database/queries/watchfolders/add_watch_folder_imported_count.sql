UPDATE watch_folders
SET imported_count = imported_count + $2
WHERE id = $1;
