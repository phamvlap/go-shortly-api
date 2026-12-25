-- Create index "idx_verification_codes_hash_purpose" to table: "verification_codes"
CREATE INDEX "idx_verification_codes_hash_purpose" ON "public"."verification_codes" ("code_hash", "purpose") WHERE (deleted_at IS NULL);
-- Create index "idx_verification_codes_user_purpose_created" to table: "verification_codes"
CREATE INDEX "idx_verification_codes_user_purpose_created" ON "public"."verification_codes" ("user_id", "purpose", "created_at" DESC) WHERE (deleted_at IS NULL);
