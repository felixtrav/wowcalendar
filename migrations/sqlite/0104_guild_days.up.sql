-- Whole days officers mark on the calendar, such as a break or an anniversary.
CREATE TABLE "guild_days" (
  "id" TEXT NOT NULL,
  "title" TEXT NOT NULL,
  "note" TEXT NOT NULL,
  "start_date" TEXT NOT NULL,
  "end_date" TEXT NOT NULL,
  "yearly" NUMERIC NOT NULL,
  "created_at" DATETIME NOT NULL,
  "updated_at" DATETIME NOT NULL,
  PRIMARY KEY ("id")
);
