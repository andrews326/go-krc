CREATE KEYSPACE IF NOT EXISTS analytics
  WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};

USE analytics;

CREATE TABLE IF NOT EXISTS events (
  event_id uuid PRIMARY KEY,
  user_id text,
  event_type text,
  page text,
  response_time double,
  created_at timestamp
);

CREATE TABLE IF NOT EXISTS events_by_day (
  day text,
  event_id uuid,
  user_id text,
  event_type text,
  response_time double,
  created_at timestamp,
  PRIMARY KEY (day, event_id)
) WITH CLUSTERING ORDER BY (event_id DESC);
