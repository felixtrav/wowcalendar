-- Raid leaders plan who goes in which raid group. Empty plans have no row.
CREATE TABLE "run_comps" (
  "event_id" TEXT NOT NULL,
  "occurrence_at" DATETIME NOT NULL,
  "members_json" TEXT NOT NULL,
  "updated_at" DATETIME NOT NULL,
  PRIMARY KEY ("event_id", "occurrence_at"),
  CONSTRAINT "fk_run_comps_event_id" FOREIGN KEY ("event_id") REFERENCES "events" ("id") ON DELETE CASCADE
);
