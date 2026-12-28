SELECT
    metadata.file_id,
    file.name,
    COALESCE(metadata.datetime_original, ''),
    COALESCE(metadata.datetime, '')
FROM image_metadata AS metadata
JOIN home_file AS file ON file.id = metadata.file_id;
