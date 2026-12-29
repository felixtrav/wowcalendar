-- Loot systems, default weekly guild runs, and Upper Blackrock Spire as a 10-player dungeon only.
ALTER TABLE `events` ADD COLUMN `loot_system` VARCHAR(32) NOT NULL DEFAULT '';

ALTER TABLE `events` ADD COLUMN `guild_run` BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE `event_overrides` ADD COLUMN `loot_system` VARCHAR(32);

-- Nights that go elsewhere keep the size they inherited from the series.
UPDATE `event_overrides` SET `run_type` = 'dungeon-5'
WHERE `run_type` IS NULL AND `instance_id` <> 'upper-blackrock-spire'
  AND `event_id` IN (SELECT `id` FROM `events` WHERE `instance_id` = 'upper-blackrock-spire' AND `run_type` = 'dungeon-5');

UPDATE `event_overrides` SET `run_type` = 'dungeon-10'
WHERE `instance_id` = 'upper-blackrock-spire'
  OR (`instance_id` IS NULL AND `run_type` = 'dungeon-5'
    AND `event_id` IN (SELECT `id` FROM `events` WHERE `instance_id` = 'upper-blackrock-spire'));

UPDATE `events` SET `run_type` = 'dungeon-10' WHERE `instance_id` = 'upper-blackrock-spire';
