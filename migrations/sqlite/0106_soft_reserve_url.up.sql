-- Where a run's soft reserve sheet is.
ALTER TABLE "events" ADD COLUMN "soft_reserve_url" TEXT NOT NULL DEFAULT '';

ALTER TABLE "event_overrides" ADD COLUMN "soft_reserve_url" TEXT;
