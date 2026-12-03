CREATE INDEX IF NOT EXISTS idx_notifications_created_id ON notifications(created_at DESC, id DESC);
