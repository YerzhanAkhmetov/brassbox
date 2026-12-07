-- name: ListTypes :many
SELECT id, block_id, name, icon, color, kind, template, has_status, is_system, sort
FROM item_type
WHERE block_id = ?
ORDER BY sort;

-- name: GetType :one
SELECT id, block_id, name, icon, color, kind, template, has_status, is_system, sort
FROM item_type
WHERE id = ?;

-- name: MaxTypeSort :one
SELECT CAST(coalesce(max(sort), 0) AS INTEGER) FROM item_type WHERE block_id = ?;

-- name: CreateType :exec
INSERT INTO item_type (id, block_id, name, icon, color, kind, template, has_status, is_system, sort)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateType :exec
UPDATE item_type
SET name = ?, icon = ?, color = ?, kind = ?, template = ?, has_status = ?
WHERE id = ?;

-- name: SetTypeSort :exec
UPDATE item_type SET sort = ? WHERE id = ?;

-- name: DeleteType :exec
DELETE FROM item_type WHERE id = ?;

-- name: ListTypeSections :many
SELECT s.id, s.type_id, s.name, s.sort
FROM type_section s
JOIN item_type t ON t.id = s.type_id
WHERE t.block_id = ?
ORDER BY s.type_id, s.sort;

-- name: ListTypeFields :many
SELECT f.id, f.type_section_id, f.label, f.kind, f.sort
FROM type_field f
JOIN type_section s ON s.id = f.type_section_id
JOIN item_type t ON t.id = s.type_id
WHERE t.block_id = ?
ORDER BY f.type_section_id, f.sort;

-- name: CreateTypeSection :exec
INSERT INTO type_section (id, type_id, name, sort) VALUES (?, ?, ?, ?);

-- name: CreateTypeField :exec
INSERT INTO type_field (id, type_section_id, label, kind, sort) VALUES (?, ?, ?, ?, ?);

-- name: DeleteTypeSections :exec
DELETE FROM type_section WHERE type_id = ?;

-- name: CountTypeItems :one
SELECT count(*) FROM item WHERE type_id = ?;

-- name: ReassignTypeItems :exec
UPDATE item
SET type_id = sqlc.arg(to_type),
    status = CASE WHEN CAST(sqlc.arg(has_status) AS INTEGER) = 1 THEN coalesce(status, 'open') ELSE NULL END
WHERE type_id = sqlc.arg(from_type);

-- name: OpenTypeItemsStatus :exec
UPDATE item SET status = 'open' WHERE type_id = ? AND status IS NULL;
