-- +migrate Up
drop table if exists image_tags cascade;
drop table if exists story_views cascade;
drop table if exists reposts cascade;
drop table if exists comment_likes cascade;
drop table if exists image_hashtags cascade;
drop table if exists hashtags cascade;
drop table if exists saved_posts cascade;
drop table if exists stories cascade;
drop table if exists chats cascade;
drop table if exists notifications cascade;
drop table if exists follows cascade;
drop table if exists comments cascade;
drop table if exists likes cascade;
drop table if exists images cascade;
drop table if exists user_stats cascade;

-- +migrate Down
create table user_stats
(
    id              bigserial primary key,
    user_id         bigint not null,
    follower_count  bigint not null default 0,
    following_count bigint not null default 0,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now(),
    deleted_at      timestamptz null
);
create table images
(
    id         bigserial primary key,
    user_id    bigint not null,
    url        text not null default '',
    image_url  text not null default '',
    caption    text not null default '',
    like_count bigint not null default 0,
    comment_count bigint not null default 0,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);
create table likes
(
    id         bigserial primary key,
    user_id    bigint not null,
    image_id   bigint not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);
create table comments
(
    id                 bigserial primary key,
    user_id            bigint not null,
    image_id           bigint not null,
    parent_comment_id  bigint null,
    comment            text not null default '',
    created_at         timestamptz not null default now(),
    updated_at         timestamptz not null default now(),
    deleted_at         timestamptz null
);
create table follows
(
    id           bigserial primary key,
    follower_id  bigint not null,
    following_id bigint not null,
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now(),
    deleted_at   timestamptz null
);
create table notifications
(
    id bigserial primary key,
    user_id bigint not null,
    actor_id bigint not null,
    type varchar(32) not null,
    image_id bigint not null default 0,
    is_read boolean not null default false,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz,
    source_type varchar(20) not null default '',
    source_id bigint not null default 0
);
create index idx_notifications_user_id_created_at
    on notifications (user_id, created_at desc, id desc);
create index idx_notifications_user_id_is_read
    on notifications (user_id, is_read);
create index idx_notifications_deleted_at
    on notifications (deleted_at);
create unique index uq_notifications_mention_source
    on notifications (user_id, actor_id, type, source_type, source_id)
    where type = 'mention' and deleted_at is null;
create index idx_notifications_mention_source
    on notifications (source_type, source_id)
    where type = 'mention';
create table chats
(
    id         bigserial primary key,
    sender_id  bigint not null,
    recipient_id bigint not null,
    content    text not null default '',
    read_at    timestamptz null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);
create table stories
(
    id         bigserial primary key,
    user_id    bigint not null,
    image_url  text not null default '',
    expires_at timestamptz not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);
create table saved_posts
(
    id         bigserial primary key,
    user_id    bigint not null,
    image_id   bigint not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);
create table hashtags
(
    id         bigserial primary key,
    name       text not null,
    created_at timestamptz not null default now(),
    constraint uq_hashtags_name unique (name)
);
create table image_hashtags
(
    id         bigserial primary key,
    image_id   bigint not null,
    hashtag_id bigint not null,
    created_at timestamptz not null default now(),
    constraint fk_image_hashtags_image_id
        foreign key (image_id) references images (id) on delete cascade,
    constraint fk_image_hashtags_hashtag_id
        foreign key (hashtag_id) references hashtags (id) on delete cascade,
    constraint uq_image_hashtags_image_id_hashtag_id
        unique (image_id, hashtag_id)
);
create index idx_image_hashtags_hashtag_id on image_hashtags (hashtag_id);
create index idx_image_hashtags_image_id on image_hashtags (image_id);
create table comment_likes
(
    id         bigserial primary key,
    user_id    bigint not null,
    comment_id bigint not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);
create table reposts
(
    id         bigserial primary key,
    user_id    bigint not null,
    image_id   bigint not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);
create table image_tags
(
    id           bigserial primary key,
    image_id     bigint not null,
    tagged_user_id bigint not null,
    x            double precision not null default 0,
    y            double precision not null default 0,
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now(),
    deleted_at   timestamptz null
);
create table story_views
(
    id            bigserial primary key,
    story_id      bigint not null,
    viewer_user_id bigint not null,
    created_at    timestamptz not null default now(),
    updated_at    timestamptz not null default now(),
    deleted_at    timestamptz null
);
