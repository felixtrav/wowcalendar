-- Which attunements and keys a character has. Members no longer mark raid bosses themselves.
ALTER TABLE "characters" ADD COLUMN "access_to" VARCHAR(255) NOT NULL DEFAULT '';

DROP TABLE "character_kills";

-- Only roles the class has a spec for.
UPDATE "characters" SET "role" = 'dps'
WHERE ("class" IN ('hunter', 'mage', 'rogue', 'warlock') AND "role" <> 'dps')
  OR ("class" = 'priest' AND "role" = 'tank')
  OR ("class" = 'warrior' AND "role" = 'healer');
