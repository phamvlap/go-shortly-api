-- Modify "users" table
ALTER TABLE "public"."users" ADD COLUMN "status" character varying(20) NOT NULL DEFAULT 'active', ADD COLUMN "suspended_at" timestamptz NULL;
