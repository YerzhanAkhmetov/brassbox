-- name: ListBlocks :many
SELECT b.id, b.name, b.icon, b.color, b.kind, b.sort, b.is_system, b.settings, b.created_at,
       (SELECT count(*) FROM item i WHERE i.block_id = b.id) AS item_count
FROM block b
ORDER BY b.sort, b.created_at;

-- name: GetBlock :one
SELECT id, name, icon, color, kind, sort, is_system, settings, created_at
FROM block
WHERE id = ?;

-- name: BlockNameTaken :one
SELECT count(*) FROM block WHERE name_norm = sqlc.arg(name_norm) AND id <> sqlc.arg(id);

-- name: MaxBlockSort :one
SELECT CAST(coalesce(max(sort), 0) AS INTEGER) FROM block;

-- name: CreateBlock :exec
INSERT INTO block (id, name, name_norm, icon, color, kind, sort, is_system, settings, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateBlock :exec
UPDATE block
SET name = ?, name_norm = ?, icon = ?, color = ?, settings = ?
WHERE id = ?;

-- name: SetBlockSort :exec
UPDATE block SET sort = ? WHERE id = ?;

-- name: CountBlockContent :one
SELECT (SELECT count(*) FROM item i WHERE i.block_id = sqlc.arg(id)) AS items,
       (SELECT count(*) FROM folder f WHERE f.block_id = sqlc.arg(id)) AS folders;

-- name: DeleteBlock :exec
DELETE FROM block WHERE id = ?;
