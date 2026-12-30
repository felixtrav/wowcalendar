-- Where the bot posts a run on Discord, and the posts it keeps up to date there.
ALTER TABLE `events` ADD COLUMN `discord_hidden` BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE `events` ADD COLUMN `discord_channel_id` VARCHAR(32) NOT NULL DEFAULT '';

CREATE TABLE `discord_posts` (
  `event_id` VARCHAR(36) NOT NULL,
  `occurrence_at` DATETIME(6) NOT NULL,
  `channel_id` VARCHAR(32) NOT NULL,
  `message_id` VARCHAR(32) NOT NULL,
  `content_hash` VARCHAR(64) NOT NULL,
  `live` BOOLEAN NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  `updated_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`event_id`, `occurrence_at`),
  CONSTRAINT `fk_discord_posts_event_id` FOREIGN KEY (`event_id`) REFERENCES `events` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE INDEX `ix_discord_posts_message` ON `discord_posts` (`message_id`);
