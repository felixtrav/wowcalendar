-- Where a run's soft reserve sheet is.
ALTER TABLE `events` ADD COLUMN `soft_reserve_url` VARCHAR(500) NOT NULL DEFAULT '';

ALTER TABLE `event_overrides` ADD COLUMN `soft_reserve_url` VARCHAR(500);
