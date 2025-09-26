-- add page column if missing
ALTER TABLE analytics.events_by_day ADD page text;

-- create a plain events table if you want a flat table too
CREATE TABLE IF NOT EXISTS analytics.events (
  event_id uuid PRIMARY KEY,
  user_id text,
  event_type text,
  page text,
  response_time double,
  created_at timestamp
);
