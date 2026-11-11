-- Create "users" table
CREATE TABLE "public"."users" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "email" character varying(256) NOT NULL,
  "username" character varying(256) NOT NULL,
  "password" character varying(256) NOT NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_email_active" to table: "users"
CREATE UNIQUE INDEX "idx_email_active" ON "public"."users" ("email") WHERE (deleted_at IS NULL);
-- Create index "idx_username_active" to table: "users"
CREATE UNIQUE INDEX "idx_username_active" ON "public"."users" ("username") WHERE (deleted_at IS NULL);
-- Create index "idx_users_deleted_at" to table: "users"
CREATE INDEX "idx_users_deleted_at" ON "public"."users" ("deleted_at");
