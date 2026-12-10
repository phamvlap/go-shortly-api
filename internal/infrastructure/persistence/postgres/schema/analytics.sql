-- Analytics schema managed via raw SQL because PostgreSQL declarative
-- partitioning (PARTITION BY RANGE) is not supported by GORM tags.

CREATE TABLE "public"."click_events" (
  "event_id" uuid NOT NULL,
  "url_id" uuid NOT NULL,
  "occurred_at" timestamptz NOT NULL,
  "referrer_host" text NULL,
  "country_code" character(2) NULL,
  "device_type" text NOT NULL,
  "browser" text NOT NULL,
  "is_bot" boolean NOT NULL DEFAULT false,
  "visitor_hash" bytea NULL,
  PRIMARY KEY ("event_id", "occurred_at")
) PARTITION BY RANGE ("occurred_at");

CREATE INDEX "idx_click_events_url_occurred_human"
  ON "public"."click_events" ("url_id", "occurred_at")
  WHERE (NOT "is_bot");
