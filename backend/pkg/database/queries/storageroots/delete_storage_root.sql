-- Unregisters a storage root; its home_file rows leave the index beforehand (RemoveSubtreeFromIndex).
DELETE FROM storage_root
WHERE id = $1;
