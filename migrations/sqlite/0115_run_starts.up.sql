-- Raid leaders start a run, which locks its roster for members. Unlocking it removes the row.
CREATE TABLE "run_starts" (
  "event_id" TEXT NOT NULL,
  "occurrence_at" DATETIME NOT NULL,
  "created_at" DATETIME NOT NULL,
  PRIMARY KEY ("event_id", "occurrence_at"),
  CONSTRAINT "fk_run_starts_event_id" FOREIGN KEY ("event_id") REFERENCES "events" ("id") ON DELETE CASCADE
);
