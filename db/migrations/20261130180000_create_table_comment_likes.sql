-- +migrate Up
create table comment_likes
(
    id         bigserial   primary key,
    user_id    bigint      not null,
    comment_id bigint      not null,
    created_at timestamptz not null default now(),

    constraint fk_comment_likes_user_id
        foreign key (user_id) references users (id) on delete cascade,
    constraint fk_comment_likes_comment_id
        foreign key (comment_id) references comments (id) on delete cascade,
    constraint uq_comment_likes_user_id_comment_id
        unique (user_id, comment_id)
);

-- Like counts and "liked by me" lookups are keyed by comment.
create index idx_comment_likes_comment_id
    on comment_likes (comment_id);

-- +migrate Down
drop index if exists idx_comment_likes_comment_id;
drop table comment_likes;
