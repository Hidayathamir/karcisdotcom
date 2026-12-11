-- +migrate Up
create index idx_stories_user_id
on stories (user_id);

-- +migrate Down
drop index if exists idx_stories_user_id;
