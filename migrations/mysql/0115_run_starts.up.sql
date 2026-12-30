-- Raid leaders start a run, which locks its roster for members. Unlocking it removes the row.
CREATE TABLE `run_starts` (
  `event_id` VARCHAR(36) NOT NULL,
  `occurrence_at` DATETIME(6) NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`event_id`, `occurrence_at`),
  CONSTRAINT `fk_run_starts_event_id` FOREIGN KEY (`event_id`) REFERENCES `events` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
