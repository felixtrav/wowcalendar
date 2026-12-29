CREATE TABLE "feed_tokens" (
  "id" VARCHAR(36) NOT NULL,
  "user_id" VARCHAR(36) NOT NULL,
  "token_hash" VARCHAR(64) NOT NULL,
  "last_used_at" TIMESTAMPTZ,
  "created_at" TIMESTAMPTZ NOT NULL,
  "updated_at" TIMESTAMPTZ NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_feed_tokens_user_id" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE
);

CREATE UNIQUE INDEX "ux_feed_tokens_user" ON "feed_tokens" ("user_id");

CREATE UNIQUE INDEX "ux_feed_tokens_hash" ON "feed_tokens" ("token_hash");
