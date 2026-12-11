-- +migrate Up
create table image_hashtags
(
    id         bigserial   primary key,
    image_id   bigint      not null,
    hashtag_id bigint      not null,
    created_at timestamptz not null default now(),

    constraint fk_image_hashtags_image_id
        foreign key (image_id) references images (id) on delete cascade,
    constraint fk_image_hashtags_hashtag_id
        foreign key (hashtag_id) references hashtags (id) on delete cascade,
    constraint uq_image_hashtags_image_id_hashtag_id
        unique (image_id, hashtag_id)
);

-- Tag pages resolve edges by hashtag; deletes and caption edits resolve them by
-- image.
create index idx_image_hashtags_hashtag_id
    on image_hashtags (hashtag_id);

create index idx_image_hashtags_image_id
    on image_hashtags (image_id);

-- +migrate Down
drop index if exists idx_image_hashtags_image_id;
drop index if exists idx_image_hashtags_hashtag_id;
drop table image_hashtags;
