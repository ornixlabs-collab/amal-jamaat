-- Indexes for the queries that run often or delete in bulk.

-- Sync: items changed since a time.
CREATE INDEX amal_items_updated ON amal_items (updated_at);

-- Deleting an item cascades to its logs; the log key starts with the account.
CREATE INDEX daily_logs_item ON daily_logs (item_id);

-- Hourly cleanup of old reports and views (keep-reports setting).
CREATE INDEX daily_logs_day ON daily_logs (day);
CREATE INDEX report_views_viewed ON report_views (viewed_at);

-- Deleting an account sets these to null.
CREATE INDEX report_views_viewer ON report_views (viewer_id);
CREATE INDEX role_log_actor ON role_log (actor_id);
CREATE INDEX role_log_target ON role_log (target_id);

-- Disbanding a group cascades to its sub-groups.
CREATE INDEX groups_parent ON groups (parent_id);
