-- +migrate Up
create index idx_stories_deleted_at
on stories (deleted_at);

-- +migrate Down
drop index if exists idx_stories_deleted_at;
