-- Whether someone sees the game's class and spec pictures instead of simple icons.
ALTER TABLE "user_preferences" ADD COLUMN "game_icons" NUMERIC NOT NULL DEFAULT 0;
