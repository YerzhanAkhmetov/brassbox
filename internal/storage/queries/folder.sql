-- name: ListFolders :many
SELECT id, block_id, parent_id, name, sort
FROM folder
WHERE block_id = ?
ORDER BY sort;

-- name: GetFolder :one
SELECT id, block_id, parent_id, name, sort
FROM folder
WHERE id = ?;

-- name: FolderNameTaken :one
SELECT count(*)
FROM folder
WHERE block_id = sqlc.arg(block_id)
  AND ifnull(parent_id, x'') = ifnull(CAST(sqlc.narg(parent_id) AS BLOB), x'')
  AND name_norm = sqlc.arg(name_norm)
  AND id <> sqlc.arg(id);

-- name: CreateFolder :exec
INSERT INTO folder (id, block_id, parent_id, name, name_norm, sort)
VALUES (?, ?, ?, ?, ?, ?);

-- name: RenameFolder :exec
UPDATE folder SET name = ?, name_norm = ? WHERE id = ?;

-- name: PlaceFolder :exec
UPDATE folder SET parent_id = ?, sort = ? WHERE id = ?;

-- name: DeleteFolder :exec
DELETE FROM folder WHERE id = ?;

-- name: CountFolderItems :one
SELECT count(*) FROM item WHERE folder_id = ?;

-- name: MaxItemSortInFolder :one
SELECT CAST(coalesce(max(sort), 0) AS INTEGER)
FROM item
WHERE block_id = sqlc.arg(block_id)
  AND ifnull(folder_id, x'') = ifnull(CAST(sqlc.narg(folder_id) AS BLOB), x'');

-- name: MoveFolderItems :exec
UPDATE item
SET folder_id = sqlc.narg(to_folder), sort = sort + sqlc.arg(shift)
WHERE folder_id = sqlc.arg(from_folder);

-- name: DeleteFolderSearch :exec
DELETE FROM item_fts WHERE rowid IN (SELECT seq FROM item WHERE folder_id = ?);

-- name: DeleteFolderItems :exec
DELETE FROM item WHERE folder_id = ?;
