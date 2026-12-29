-- Admin logins without Discord, the characters members own, and who has killed which raid boss.
ALTER TABLE `users` ADD COLUMN `password_hash` VARCHAR(255) NOT NULL DEFAULT '';

ALTER TABLE `signups` ADD COLUMN `no_show` BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE `characters` (
  `id` VARCHAR(36) NOT NULL,
  `user_id` VARCHAR(36) NOT NULL,
  `name` VARCHAR(32) NOT NULL,
  `class` VARCHAR(16) NOT NULL,
  `role` VARCHAR(16) NOT NULL,
  `level` INT NOT NULL,
  `race` VARCHAR(32) NOT NULL DEFAULT '',
  `faction` VARCHAR(16) NOT NULL DEFAULT '',
  `source` VARCHAR(16) NOT NULL,
  `external_id` VARCHAR(64) NOT NULL DEFAULT '',
  `main` BOOLEAN NOT NULL,
  `synced_at` DATETIME(6),
  `created_at` DATETIME(6) NOT NULL,
  `updated_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_characters_1` CHECK (class IN ('druid', 'hunter', 'mage', 'paladin', 'priest', 'rogue', 'shaman', 'warlock', 'warrior')),
  CONSTRAINT `ck_characters_2` CHECK (role IN ('tank', 'healer', 'dps')),
  CONSTRAINT `ck_characters_3` CHECK (source IN ('manual', 'battlenet')),
  CONSTRAINT `fk_characters_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE UNIQUE INDEX `ux_characters_name` ON `characters` (`user_id`, `name`);

CREATE TABLE `character_kills` (
  `character_id` VARCHAR(36) NOT NULL,
  `boss_id` VARCHAR(64) NOT NULL,
  `resets_at` DATETIME(6) NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`character_id`, `boss_id`, `resets_at`),
  CONSTRAINT `fk_character_kills_character_id` FOREIGN KEY (`character_id`) REFERENCES `characters` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE INDEX `ix_character_kills_reset` ON `character_kills` (`resets_at`);

CREATE TABLE `run_kills` (
  `event_id` VARCHAR(36) NOT NULL,
  `occurrence_at` DATETIME(6) NOT NULL,
  `boss_id` VARCHAR(64) NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`event_id`, `occurrence_at`, `boss_id`),
  CONSTRAINT `fk_run_kills_event_id` FOREIGN KEY (`event_id`) REFERENCES `events` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
