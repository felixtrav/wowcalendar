-- Which raid bosses a run is going for, and which way in it takes.
ALTER TABLE "events" ADD COLUMN "planned_bosses" TEXT NOT NULL DEFAULT '';

ALTER TABLE "events" ADD COLUMN "entrance" TEXT NOT NULL DEFAULT '';

ALTER TABLE "event_overrides" ADD COLUMN "planned_bosses" TEXT;

ALTER TABLE "event_overrides" ADD COLUMN "entrance" TEXT;
