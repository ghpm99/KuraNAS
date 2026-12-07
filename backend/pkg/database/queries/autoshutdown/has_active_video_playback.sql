SELECT EXISTS (
    SELECT 1
    FROM video_playback_state
    WHERE is_paused = FALSE
      AND completed = FALSE
      AND last_update >= NOW() - INTERVAL '2 minutes'
)
