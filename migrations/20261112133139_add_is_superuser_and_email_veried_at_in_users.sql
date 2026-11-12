-- Modify "users" table
ALTER TABLE "public"."users" ADD COLUMN "is_super_user" boolean NULL DEFAULT false, ADD COLUMN "email_verified_at" timestamptz NULL;
