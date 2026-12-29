-- Characters and sign-ups name a talent spec, which decides the role.
ALTER TABLE `characters` ADD COLUMN `spec` VARCHAR(32) NOT NULL DEFAULT '';
ALTER TABLE `characters` ADD COLUMN `off_spec` VARCHAR(32) NOT NULL DEFAULT '';
ALTER TABLE `signups` ADD COLUMN `spec` VARCHAR(32) NOT NULL DEFAULT '';

-- Fill in what the role leaves no doubt about. Imported characters started as
-- DPS without anyone choosing it, so that says nothing here.
UPDATE `characters` SET `spec` = CASE
  WHEN `class` = 'druid' AND `role` = 'tank' THEN 'feral-tank'
  WHEN `class` = 'druid' AND `role` = 'healer' THEN 'restoration'
  WHEN `class` = 'paladin' AND `role` = 'tank' THEN 'protection'
  WHEN `class` = 'paladin' AND `role` = 'healer' THEN 'holy'
  WHEN `class` = 'shaman' AND `role` = 'tank' THEN 'enhancement-tank'
  WHEN `class` = 'shaman' AND `role` = 'healer' THEN 'restoration'
  WHEN `class` = 'warrior' AND `role` = 'tank' THEN 'protection'
  ELSE '' END;

UPDATE `signups` SET `spec` = CASE
  WHEN `class` = 'druid' AND `role` = 'tank' THEN 'feral-tank'
  WHEN `class` = 'druid' AND `role` = 'healer' THEN 'restoration'
  WHEN `class` = 'paladin' AND `role` = 'tank' THEN 'protection'
  WHEN `class` = 'paladin' AND `role` = 'healer' THEN 'holy'
  WHEN `class` = 'shaman' AND `role` = 'tank' THEN 'enhancement-tank'
  WHEN `class` = 'shaman' AND `role` = 'healer' THEN 'restoration'
  WHEN `class` = 'warrior' AND `role` = 'tank' THEN 'protection'
  WHEN `class` = 'paladin' AND `role` = 'dps' THEN 'retribution'
  WHEN `class` = 'priest' AND `role` = 'dps' THEN 'shadow'
  ELSE '' END;
