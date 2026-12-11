-- +migrate Up
alter table comments add constraint
fk_comments_parent_comment_id foreign key (parent_comment_id) references comments (id) on delete cascade;

-- +migrate Down
alter table comments drop constraint fk_comments_parent_comment_id;