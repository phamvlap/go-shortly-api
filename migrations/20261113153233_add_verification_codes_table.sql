-- Create "verification_codes" table
CREATE TABLE "public"."verification_codes" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "code_hash" character varying(64) NOT NULL,
  "purpose" character varying(64) NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "used_at" timestamptz NULL,
  "user_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_verification_codes_user" FOREIGN KEY ("user_id") REFERENCES "public"."users" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);
-- Create index "idx_verification_codes_deleted_at" to table: "verification_codes"
CREATE INDEX "idx_verification_codes_deleted_at" ON "public"."verification_codes" ("deleted_at");
