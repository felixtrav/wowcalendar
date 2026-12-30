-- Which member each Battle.net account belongs to: one Discord account can have several, but not the other way around.
CREATE TABLE "battle_net_accounts" (
  "id" TEXT NOT NULL,
  "user_id" TEXT NOT NULL,
  "created_at" DATETIME NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_battle_net_accounts_user_id" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE
);

CREATE INDEX "ix_battle_net_accounts_user" ON "battle_net_accounts" ("user_id");
