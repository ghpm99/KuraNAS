UPDATE image_metadata AS metadata
SET taken_at = named.taken_at
FROM unnest($1::INT[], $2::TIMESTAMPTZ[]) AS named (file_id, taken_at)
WHERE metadata.file_id = named.file_id
    AND metadata.taken_at IS DISTINCT FROM named.taken_at;
