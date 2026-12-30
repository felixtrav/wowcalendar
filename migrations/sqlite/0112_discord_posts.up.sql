-- Where the bot posts a run on Discord, and the posts it keeps up to date there.
ALTER TABLE "events" ADD COLUMN "discord_hidden" NUMERIC NOT NULL DEFAULT 0;

ALTER TABLE "events" ADD COLUMN "discord_channel_id" TEXT NOT NULL DEFAULT '';

CREATE TABLE "discord_posts" (
  "event_id" TEXT NOT NULL,
  "occurrence_at" DATETIME NOT NULL,
  "channel_id" TEXT NOT NULL,
  "message_id" TEXT NOT NULL,
  "content_hash" TEXT NOT NULL,
  "live" NUMERIC NOT NULL,
  "created_at" DATETIME NOT NULL,
  "updated_at" DATETIME NOT NULL,
  PRIMARY KEY ("event_id", "occurrence_at"),
  CONSTRAINT "fk_discord_posts_event_id" FOREIGN KEY ("event_id") REFERENCES "events" ("id") ON DELETE CASCADE
);

CREATE INDEX "ix_discord_posts_message" ON "discord_posts" ("message_id");
