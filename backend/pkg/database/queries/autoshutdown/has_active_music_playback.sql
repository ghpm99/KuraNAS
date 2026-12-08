SELECT EXISTS (
    SELECT 1
    FROM player_state
    WHERE is_playing = TRUE
      AND updated_at >= NOW() - INTERVAL '2 minutes'
)
