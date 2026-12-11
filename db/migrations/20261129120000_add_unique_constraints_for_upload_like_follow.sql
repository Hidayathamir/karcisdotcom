-- +migrate Up
-- Rows created before these constraints existed can already contain duplicates,
-- which would make the unique indexes fail. Keep the earliest row of each group.
delete from images i
    using images d
where i.url = d.url
  and i.deleted_at is null
  and d.deleted_at is null
  and i.id > d.id;

delete from likes l
    using likes d
where l.user_id = d.user_id
  and l.image_id = d.image_id
  and l.deleted_at is null
  and d.deleted_at is null
  and l.id > d.id;

delete from follows f
    using follows d
where f.follower_id = d.follower_id
  and f.following_id = d.following_id
  and f.deleted_at is null
  and d.deleted_at is null
  and f.id > d.id;

delete from follows
where follower_id = following_id;

-- Partial indexes: a soft-deleted row must not block re-uploading, re-liking or
-- re-following the same pair later.
create unique index idx_images_url_active
    on images (url)
    where deleted_at is null;

create unique index idx_likes_user_id_image_id_active
    on likes (user_id, image_id)
    where deleted_at is null;

create unique index idx_follows_follower_id_following_id_active
    on follows (follower_id, following_id)
    where deleted_at is null;

alter table follows
    add constraint chk_follows_no_self_follow
        check (follower_id <> following_id);

-- +migrate Down
alter table follows
    drop constraint if exists chk_follows_no_self_follow;

drop index if exists idx_follows_follower_id_following_id_active;
drop index if exists idx_likes_user_id_image_id_active;
drop index if exists idx_images_url_active;
