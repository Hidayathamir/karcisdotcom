-- +migrate Up
alter table comments add column parent_comment_id bigint null;

-- +migrate Down
alter table comments drop column parent_comment_id;