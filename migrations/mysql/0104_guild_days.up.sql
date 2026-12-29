-- Whole days officers mark on the calendar, such as a break or an anniversary.
CREATE TABLE `guild_days` (
  `id` VARCHAR(36) NOT NULL,
  `title` VARCHAR(80) NOT NULL,
  `note` VARCHAR(500) NOT NULL,
  `start_date` VARCHAR(10) NOT NULL,
  `end_date` VARCHAR(10) NOT NULL,
  `yearly` BOOLEAN NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  `updated_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
