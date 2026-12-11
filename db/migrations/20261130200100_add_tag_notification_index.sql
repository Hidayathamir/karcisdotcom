-- +migrate Up
-- One tag notification per (recipient, actor, image). The partial predicate
-- keeps a soft-deleted row from blocking a later re-tag notification.
create unique index uq_notifications_tag_image_user
    on notifications (user_id, actor_id, type, image_id)
    where type = 'tag' and deleted_at is null;

create index idx_notifications_tag_image
    on notifications (image_id)
    where type = 'tag';

-- +migrate Down
drop index if exists idx_notifications_tag_image;
drop index if exists uq_notifications_tag_image_user;
