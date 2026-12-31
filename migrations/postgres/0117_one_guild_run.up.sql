-- A raid has one weekly guild run at a time: the oldest. Others go on as ordinary repeating runs.
UPDATE "events" SET "guild_run" = FALSE WHERE "id" IN (
  SELECT "id" FROM (
    SELECT b."id" FROM "events" b JOIN "events" a ON a."instance_id" = b."instance_id" AND a."id" < b."id"
    WHERE a."guild_run" = TRUE AND b."guild_run" = TRUE AND b."instance_id" <> ''
      AND a."deleted_at" IS NULL AND b."deleted_at" IS NULL
      AND (a."series_end_at" IS NULL OR a."series_end_at" > b."start_at")
      AND (b."series_end_at" IS NULL OR b."series_end_at" > a."start_at")
  ) extra
);
