-- Whether its owner keeps a character off the Members page. Rosters show it all the same.
ALTER TABLE "characters" ADD COLUMN "hidden" NUMERIC NOT NULL DEFAULT 0;
