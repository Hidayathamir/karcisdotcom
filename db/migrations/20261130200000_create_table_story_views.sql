-- +migrate Up
create table story_views
(
    id             bigserial   primary key,
    story_id       bigint      not null,
    viewer_user_id bigint      not null,
    created_at     timestamptz not null default now(),
    constraint fk_story_views_story_id
        foreign key (story_id) references stories (id) on delete cascade,
    constraint fk_story_views_viewer_user_id
        foreign key (viewer_user_id) references users (id) on delete cascade,
    constraint uq_story_views_story_id_viewer_user_id
        unique (story_id, viewer_user_id)
);

-- The author's viewer list filters by story and pages by (created_at, id)
-- descending; the unique constraint cannot serve that order by itself.
create index idx_story_views_story_id
    on story_views (story_id, created_at desc, id desc);

-- +migrate Down
drop index if exists idx_story_views_story_id;
drop table story_views;
