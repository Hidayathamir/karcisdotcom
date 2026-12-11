-- +migrate Up
ALTER TABLE notifications ADD COLUMN source_type VARCHAR(20) NOT NULL DEFAULT '';
ALTER TABLE notifications ADD COLUMN source_id BIGINT NOT NULL DEFAULT 0;

-- One mention per (recipient, actor, source). The partial predicate keeps a
-- soft-deleted row from blocking a later re-add of the same mention.
CREATE UNIQUE INDEX uq_notifications_mention_source
	ON notifications (user_id, actor_id, type, source_type, source_id)
	WHERE type = 'mention' AND deleted_at IS NULL;

CREATE INDEX idx_notifications_mention_source
	ON notifications (source_type, source_id)
	WHERE type = 'mention';

-- +migrate Down
DROP INDEX IF EXISTS idx_notifications_mention_source;
DROP INDEX IF EXISTS uq_notifications_mention_source;
ALTER TABLE notifications DROP COLUMN IF EXISTS source_id;
ALTER TABLE notifications DROP COLUMN IF EXISTS source_type;
