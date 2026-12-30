-- Raid leaders cancel a run without deleting it. Restoring it removes the row.
CREATE TABLE "run_cancellations" (
  "event_id" TEXT NOT NULL,
  "occurrence_at" DATETIME NOT NULL,
  "reason" TEXT NOT NULL,
  "created_at" DATETIME NOT NULL,
  PRIMARY KEY ("event_id", "occurrence_at"),
  CONSTRAINT "fk_run_cancellations_event_id" FOREIGN KEY ("event_id") REFERENCES "events" ("id") ON DELETE CASCADE
);
