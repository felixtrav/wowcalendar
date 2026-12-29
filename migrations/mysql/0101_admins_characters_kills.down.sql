DROP TABLE IF EXISTS `run_kills`;
DROP TABLE IF EXISTS `character_kills`;
DROP TABLE IF EXISTS `characters`;
ALTER TABLE `users` DROP COLUMN `password_hash`;
ALTER TABLE `signups` DROP COLUMN `no_show`;
