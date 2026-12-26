-- name: CountAlbums :one
select count(*) as albums
from albums
;

-- name: CountItems :one
select count(*) as items
from items
;

-- name: ListRecentAlbums :many
select id, albumartist, album, year, added, mb_albumid
from albums
order by added desc
limit ?
;

-- name: SearchAlbums :many
select id, albumartist, album, year, added, mb_albumid
from albums
where album like '%' || cast(@query as text) || '%'
   or albumartist like '%' || cast(@query as text) || '%'
order by added desc
limit 100
;

-- name: CountAlbumItems :one
select count(*) as tracks
from items
where album_id = ?
;

-- name: FindDuplicateAlbums :many
-- pre-flight duplicate check: other albums sharing a musicbrainz id
select id, albumartist, album, year, mb_albumid
from albums
where mb_albumid = @mbid
  and id != @id
;
