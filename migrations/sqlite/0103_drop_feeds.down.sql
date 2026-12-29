CREATE TABLE "feed_tokens" (
  "id" TEXT NOT NULL,
  "user_id" TEXT NOT NULL,
  "token_hash" TEXT NOT NULL,
  "last_used_at" DATETIME,
  "created_at" DATETIME NOT NULL,
  "updated_at" DATETIME NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_feed_tokens_user_id" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE
);

CREATE UNIQUE INDEX "ux_feed_tokens_user" ON "feed_tokens" ("user_id");

CREATE UNIQUE INDEX "ux_feed_tokens_hash" ON "feed_tokens" ("token_hash");
