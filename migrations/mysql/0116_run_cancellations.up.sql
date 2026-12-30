-- Raid leaders cancel a run without deleting it. Restoring it removes the row.
CREATE TABLE `run_cancellations` (
  `event_id` VARCHAR(36) NOT NULL,
  `occurrence_at` DATETIME(6) NOT NULL,
  `reason` VARCHAR(200) NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`event_id`, `occurrence_at`),
  CONSTRAINT `fk_run_cancellations_event_id` FOREIGN KEY (`event_id`) REFERENCES `events` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
