CREATE TABLE "character_kills" (
  "character_id" TEXT NOT NULL,
  "boss_id" TEXT NOT NULL,
  "resets_at" DATETIME NOT NULL,
  "created_at" DATETIME NOT NULL,
  PRIMARY KEY ("character_id", "boss_id", "resets_at"),
  CONSTRAINT "fk_character_kills_character_id" FOREIGN KEY ("character_id") REFERENCES "characters" ("id") ON DELETE CASCADE
);

CREATE INDEX "ix_character_kills_reset" ON "character_kills" ("resets_at");

ALTER TABLE "characters" DROP COLUMN "access_to";
