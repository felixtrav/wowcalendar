-- Enhancement was two specs, one of them for tanks. It is one, as in the game.
UPDATE "characters" SET "off_spec" = '' WHERE "class" = 'shaman' AND "spec" IN ('enhancement-dps', 'enhancement-tank') AND "off_spec" IN ('enhancement-dps', 'enhancement-tank');

UPDATE "characters" SET "off_spec" = 'enhancement' WHERE "class" = 'shaman' AND "off_spec" IN ('enhancement-dps', 'enhancement-tank');

UPDATE "characters" SET "spec" = 'enhancement', "role" = 'dps' WHERE "class" = 'shaman' AND "spec" IN ('enhancement-dps', 'enhancement-tank');

UPDATE "signups" SET "spec" = 'enhancement', "role" = 'dps' WHERE "class" = 'shaman' AND "spec" IN ('enhancement-dps', 'enhancement-tank');
