CREATE INDEX IF NOT EXISTS "home_file_recently_changed_files"
    ON "home_file" ((GREATEST("created_at", "updated_at")) DESC, "id" DESC)
    WHERE "type" = 2 AND "deleted_at" IS NULL;
