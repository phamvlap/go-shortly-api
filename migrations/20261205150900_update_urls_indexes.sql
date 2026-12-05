-- Drop index "idx_urls_short_code" from table: "urls"
DROP INDEX "public"."idx_urls_short_code";
-- Create index "idx_urls_short_code" to table: "urls"
CREATE UNIQUE INDEX "idx_urls_short_code" ON "public"."urls" ("short_code") WHERE (deleted_at IS NULL);
-- Create index "idx_urls_user_created" to table: "urls"
CREATE INDEX "idx_urls_user_created" ON "public"."urls" ("user_id", "created_at" DESC, "id" DESC) WHERE (deleted_at IS NULL);
