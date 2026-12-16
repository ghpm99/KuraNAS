SELECT
    vp.id,
    vp.type,
    vp.source_path,
    vp.name,
    vp.name_key,
    vp.is_hidden,
    vp.is_auto,
    vp.group_mode,
    vp.classification,
    vp.created_at,
    vp.updated_at,
    vp.last_played_at,
    cover.video_id AS cover_video_id
FROM video_playlist vp
LEFT JOIN LATERAL (
    SELECT vpi.video_id
    FROM video_playlist_item vpi
    WHERE vpi.playlist_id = vp.id
    ORDER BY vpi.order_index
    LIMIT 1
) cover ON TRUE
WHERE vp.id = $1
LIMIT 1;
