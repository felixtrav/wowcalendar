-- Raid leaders plan who goes in which raid group. Empty plans have no row.
CREATE TABLE `run_comps` (
  `event_id` VARCHAR(36) NOT NULL,
  `occurrence_at` DATETIME(6) NOT NULL,
  `members_json` MEDIUMTEXT NOT NULL,
  `updated_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`event_id`, `occurrence_at`),
  CONSTRAINT `fk_run_comps_event_id` FOREIGN KEY (`event_id`) REFERENCES `events` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
