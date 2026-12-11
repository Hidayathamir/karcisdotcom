-- +migrate Up
create table image_tags
(
    id             bigserial        primary key,
    image_id       bigint           not null,
    tagged_user_id bigint           not null,
    x              double precision,
    y              double precision,
    created_at     timestamptz      not null default now(),

    constraint fk_image_tags_image_id
        foreign key (image_id) references images (id) on delete cascade,
    constraint fk_image_tags_tagged_user_id
        foreign key (tagged_user_id) references users (id) on delete cascade,
    constraint uq_image_tags_image_id_tagged_user_id
        unique (image_id, tagged_user_id),
    constraint chk_image_tags_x_range
        check (x is null or (x >= 0 and x <= 1)),
    constraint chk_image_tags_y_range
        check (y is null or (y >= 0 and y <= 1))
);

-- The tag list resolves edges by image; the tagged-photos page resolves them by
-- user.
create index idx_image_tags_image_id
    on image_tags (image_id);

create index idx_image_tags_tagged_user_id
    on image_tags (tagged_user_id);

-- +migrate Down
drop index if exists idx_image_tags_tagged_user_id;
drop index if exists idx_image_tags_image_id;
drop table image_tags;
