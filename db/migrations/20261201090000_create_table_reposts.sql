-- +migrate Up
create table reposts
(
    id         bigserial   primary key,
    user_id    bigint      not null,
    image_id   bigint      not null,
    created_at timestamptz not null default now(),

    constraint fk_reposts_user_id
        foreign key (user_id) references users (id) on delete cascade,
    constraint fk_reposts_image_id
        foreign key (image_id) references images (id) on delete cascade,
    constraint uq_reposts_user_id_image_id
        unique (user_id, image_id)
);

-- The list query filters by user and orders by (created_at, id) descending.
create index idx_reposts_user_id_created_at
    on reposts (user_id, created_at desc, id desc);

-- The feed query joins reposts to their original image by image_id.
create index idx_reposts_image_id
    on reposts (image_id);

-- +migrate Down
drop index if exists idx_reposts_image_id;
drop index if exists idx_reposts_user_id_created_at;
drop table reposts;
