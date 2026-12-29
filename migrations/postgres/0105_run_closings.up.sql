-- Raid leaders close and reopen runs. Without a row, a run closes a day after its scheduled end.
CREATE TABLE "run_closings" (
  "event_id" VARCHAR(36) NOT NULL,
  "occurrence_at" TIMESTAMPTZ NOT NULL,
  "closed" BOOLEAN NOT NULL,
  "updated_at" TIMESTAMPTZ NOT NULL,
  PRIMARY KEY ("event_id", "occurrence_at"),
  CONSTRAINT "fk_run_closings_event_id" FOREIGN KEY ("event_id") REFERENCES "events" ("id") ON DELETE CASCADE
);
