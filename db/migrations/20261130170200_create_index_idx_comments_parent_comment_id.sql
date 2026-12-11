-- +migrate Up
create index idx_comments_parent_comment_id
on comments (parent_comment_id);

-- +migrate Down
drop index if exists idx_comments_parent_comment_id;