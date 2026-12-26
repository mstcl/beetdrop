-- Minimal mirror of beets' library schema, used for sqlc code generation.
-- Only the columns queried by beetdrop are included

create table albums (
    id integer primary key,
    artpath blob not null default '',
    added real not null default 0.0,
    album text not null default '',
    albumartist text not null default '',
    albumtype text not null default '',
    albumstatus text not null default '',
    comp integer not null default 0,
    genre text not null default '',
    year integer not null default 0,
    disctotal integer not null default 1,
    mb_albumid text not null default ''
);

create table items (
    id integer primary key,
    path blob not null default '',
    album_id integer not null default 0,
    title text not null default '',
    artist text not null default '',
    album text not null default '',
    albumartist text not null default '',
    genre text not null default '',
    year integer not null default 0,
    track integer not null default 0,
    tracktotal integer not null default 0,
    disc integer not null default 0,
    disctotal integer not null default 1
);
