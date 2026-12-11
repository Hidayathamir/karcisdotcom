-- +migrate Up
create table saved_posts
(
    id         bigserial   primary key,
    user_id    bigint      not null,
    image_id   bigint      not null,
    created_at timestamptz not null default now(),

    constraint fk_saved_posts_user_id
        foreign key (user_id) references users (id) on delete cascade,
    constraint fk_saved_posts_image_id
        foreign key (image_id) references images (id) on delete cascade,
    constraint uq_saved_posts_user_id_image_id
        unique (user_id, image_id)
);

-- The list query filters by user and orders by (created_at, id) descending.
create index idx_saved_posts_user_id_created_at
    on saved_posts (user_id, created_at desc, id desc);

-- +migrate Down
drop index if exists idx_saved_posts_user_id_created_at;
drop table saved_posts;
