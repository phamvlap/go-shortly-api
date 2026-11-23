-- Create "urls" table
CREATE TABLE "public"."urls" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "user_id" uuid NOT NULL,
  "short_code" character varying(255) NOT NULL,
  "original_url" text NOT NULL,
  "status" character varying(20) NOT NULL,
  "expires_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_urls_user" FOREIGN KEY ("user_id") REFERENCES "public"."users" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);
-- Create index "idx_urls_deleted_at" to table: "urls"
CREATE INDEX "idx_urls_deleted_at" ON "public"."urls" ("deleted_at");
-- Create index "idx_urls_short_code" to table: "urls"
CREATE UNIQUE INDEX "idx_urls_short_code" ON "public"."urls" ("short_code");
