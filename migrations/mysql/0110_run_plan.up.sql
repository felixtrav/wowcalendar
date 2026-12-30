-- Which raid bosses a run is going for, and which way in it takes.
ALTER TABLE `events` ADD COLUMN `planned_bosses` VARCHAR(500) NOT NULL DEFAULT '';

ALTER TABLE `events` ADD COLUMN `entrance` VARCHAR(64) NOT NULL DEFAULT '';

ALTER TABLE `event_overrides` ADD COLUMN `planned_bosses` VARCHAR(500);

ALTER TABLE `event_overrides` ADD COLUMN `entrance` VARCHAR(64);
