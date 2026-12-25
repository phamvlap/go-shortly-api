-- Create "tags" table
CREATE TABLE "public"."tags" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "user_id" uuid NOT NULL,
  "name" character varying(50) NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_tags_user" FOREIGN KEY ("user_id") REFERENCES "public"."users" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);
-- Create index "idx_tags_deleted_at" to table: "tags"
CREATE INDEX "idx_tags_deleted_at" ON "public"."tags" ("deleted_at");
-- Create index "idx_tags_user_name" to table: "tags"
CREATE UNIQUE INDEX "idx_tags_user_name" ON "public"."tags" ("user_id", (lower((name)::text))) WHERE (deleted_at IS NULL);
-- Modify "urls" table
ALTER TABLE "public"."urls" ADD COLUMN "title" character varying(255) NULL;
-- Create "url_tags" table
CREATE TABLE "public"."url_tags" (
  "url_id" uuid NOT NULL,
  "tag_id" uuid NOT NULL,
  PRIMARY KEY ("url_id", "tag_id"),
  CONSTRAINT "fk_url_tags_tag" FOREIGN KEY ("tag_id") REFERENCES "public"."tags" ("id") ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT "fk_url_tags_url" FOREIGN KEY ("url_id") REFERENCES "public"."urls" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);
-- Create index "idx_url_tags_tag_id" to table: "url_tags"
CREATE INDEX "idx_url_tags_tag_id" ON "public"."url_tags" ("tag_id");
