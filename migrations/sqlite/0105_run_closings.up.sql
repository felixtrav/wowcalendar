-- Raid leaders close and reopen runs. Without a row, a run closes a day after its scheduled end.
CREATE TABLE "run_closings" (
  "event_id" TEXT NOT NULL,
  "occurrence_at" DATETIME NOT NULL,
  "closed" NUMERIC NOT NULL,
  "updated_at" DATETIME NOT NULL,
  PRIMARY KEY ("event_id", "occurrence_at"),
  CONSTRAINT "fk_run_closings_event_id" FOREIGN KEY ("event_id") REFERENCES "events" ("id") ON DELETE CASCADE
);
