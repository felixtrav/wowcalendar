-- Admin logins without Discord, the characters members own, and who has killed which raid boss.
ALTER TABLE "users" ADD COLUMN "password_hash" TEXT NOT NULL DEFAULT '';

ALTER TABLE "signups" ADD COLUMN "no_show" NUMERIC NOT NULL DEFAULT 0;

CREATE TABLE "characters" (
  "id" TEXT NOT NULL,
  "user_id" TEXT NOT NULL,
  "name" TEXT NOT NULL,
  "class" TEXT NOT NULL,
  "role" TEXT NOT NULL,
  "level" INTEGER NOT NULL,
  "race" TEXT NOT NULL DEFAULT '',
  "faction" TEXT NOT NULL DEFAULT '',
  "source" TEXT NOT NULL,
  "external_id" TEXT NOT NULL DEFAULT '',
  "main" NUMERIC NOT NULL,
  "synced_at" DATETIME,
  "created_at" DATETIME NOT NULL,
  "updated_at" DATETIME NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "ck_characters_1" CHECK (class IN ('druid', 'hunter', 'mage', 'paladin', 'priest', 'rogue', 'shaman', 'warlock', 'warrior')),
  CONSTRAINT "ck_characters_2" CHECK (role IN ('tank', 'healer', 'dps')),
  CONSTRAINT "ck_characters_3" CHECK (source IN ('manual', 'battlenet')),
  CONSTRAINT "fk_characters_user_id" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE
);

CREATE UNIQUE INDEX "ux_characters_name" ON "characters" ("user_id", "name");

CREATE TABLE "character_kills" (
  "character_id" TEXT NOT NULL,
  "boss_id" TEXT NOT NULL,
  "resets_at" DATETIME NOT NULL,
  "created_at" DATETIME NOT NULL,
  PRIMARY KEY ("character_id", "boss_id", "resets_at"),
  CONSTRAINT "fk_character_kills_character_id" FOREIGN KEY ("character_id") REFERENCES "characters" ("id") ON DELETE CASCADE
);

CREATE INDEX "ix_character_kills_reset" ON "character_kills" ("resets_at");

CREATE TABLE "run_kills" (
  "event_id" TEXT NOT NULL,
  "occurrence_at" DATETIME NOT NULL,
  "boss_id" TEXT NOT NULL,
  "created_at" DATETIME NOT NULL,
  PRIMARY KEY ("event_id", "occurrence_at", "boss_id"),
  CONSTRAINT "fk_run_kills_event_id" FOREIGN KEY ("event_id") REFERENCES "events" ("id") ON DELETE CASCADE
);
