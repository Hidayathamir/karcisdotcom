-- +migrate Up
create index idx_stories_expires_at
on stories (expires_at);

-- +migrate Down
drop index if exists idx_stories_expires_at;
