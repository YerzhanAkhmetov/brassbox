// Package repo — папки в SQLite (storage/queries/folder.sql).
package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"brassbox/internal/domain/common"
	folderModel "brassbox/internal/domain/folder/model"
	"brassbox/internal/errs"
	"brassbox/internal/storage"
	"brassbox/internal/storage/db"
)

// Querier — база или транзакция из context (storage.TxManager.Q).
type Querier interface {
	Q(ctx context.Context) (storage.DBTX, error)
}

// Repo — папки.
type Repo struct {
	q Querier
}

// New — repo папок.
func New(q Querier) *Repo {
	return &Repo{q: q}
}

func (r *Repo) queries(ctx context.Context) (*db.Queries, error) {
	conn, err := r.q.Q(ctx)
	if err != nil {
		return nil, err
	}
	return db.New(conn), nil
}

// List — все папки блока (плоско, по sort; дерево собирает вызывающий).
func (r *Repo) List(ctx context.Context, blockID common.ID) ([]folderModel.Folder, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListFolders(ctx, common.Bytes(blockID))
	if err != nil {
		return nil, fmt.Errorf("list folders: %w", err)
	}
	out := make([]folderModel.Folder, 0, len(rows))
	for _, row := range rows {
		f, err := decode(row.ID, row.BlockID, row.ParentID, row.Name, row.Sort)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// Get — папка по id (errs.ObjectNotFound).
func (r *Repo) Get(ctx context.Context, id common.ID) (folderModel.Folder, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return folderModel.Folder{}, err
	}
	row, err := q.GetFolder(ctx, common.Bytes(id))
	if errors.Is(err, sql.ErrNoRows) {
		return folderModel.Folder{}, errs.ObjectNotFound
	}
	if err != nil {
		return folderModel.Folder{}, fmt.Errorf("get folder: %w", err)
	}
	return decode(row.ID, row.BlockID, row.ParentID, row.Name, row.Sort)
}

// NameTaken — есть ли у родителя другая папка с таким нормализованным именем.
func (r *Repo) NameTaken(ctx context.Context, blockID common.ID, parentID *common.ID, nameNorm string, except common.ID) (bool, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return false, err
	}
	n, err := q.FolderNameTaken(ctx, db.FolderNameTakenParams{
		BlockID: common.Bytes(blockID), ParentID: common.OptBytes(parentID),
		NameNorm: nameNorm, ID: common.Bytes(except),
	})
	if err != nil {
		return false, fmt.Errorf("folder name taken: %w", err)
	}
	return n > 0, nil
}

// Create — новая папка.
func (r *Repo) Create(ctx context.Context, f folderModel.Folder) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	err = q.CreateFolder(ctx, db.CreateFolderParams{
		ID: common.Bytes(f.ID), BlockID: common.Bytes(f.BlockID), ParentID: common.OptBytes(f.ParentID),
		Name: f.Name, NameNorm: common.Norm(f.Name), Sort: int64(f.Sort),
	})
	if err != nil {
		return fmt.Errorf("create folder: %w", err)
	}
	return nil
}

// Rename — новое имя.
func (r *Repo) Rename(ctx context.Context, id common.ID, name string) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	err = q.RenameFolder(ctx, db.RenameFolderParams{Name: name, NameNorm: common.Norm(name), ID: common.Bytes(id)})
	if err != nil {
		return fmt.Errorf("rename folder: %w", err)
	}
	return nil
}

// Place — родитель и позиция.
func (r *Repo) Place(ctx context.Context, id common.ID, parentID *common.ID, sort int) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	err = q.PlaceFolder(ctx, db.PlaceFolderParams{ParentID: common.OptBytes(parentID), Sort: int64(sort), ID: common.Bytes(id)})
	if err != nil {
		return fmt.Errorf("place folder: %w", err)
	}
	return nil
}

// Delete — удалить пустую папку (без подпапок и записей).
func (r *Repo) Delete(ctx context.Context, id common.ID) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	if err := q.DeleteFolder(ctx, common.Bytes(id)); err != nil {
		return fmt.Errorf("delete folder: %w", err)
	}
	return nil
}

// CountItems — записей прямо в папке (без подпапок).
func (r *Repo) CountItems(ctx context.Context, id common.ID) (int, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return 0, err
	}
	n, err := q.CountFolderItems(ctx, common.Bytes(id))
	if err != nil {
		return 0, fmt.Errorf("count folder items: %w", err)
	}
	return int(n), nil
}

// MaxItemSort — наибольший sort записей в папке (nil — «Без папки»).
func (r *Repo) MaxItemSort(ctx context.Context, blockID common.ID, folderID *common.ID) (int, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return 0, err
	}
	n, err := q.MaxItemSortInFolder(ctx, db.MaxItemSortInFolderParams{
		BlockID: common.Bytes(blockID), FolderID: common.OptBytes(folderID),
	})
	if err != nil {
		return 0, fmt.Errorf("max item sort: %w", err)
	}
	return int(n), nil
}

// MoveItems — записи папки from → папка to (nil — «Без папки»), sort сдвигается на shift (встают в конец).
func (r *Repo) MoveItems(ctx context.Context, from common.ID, to *common.ID, shift int) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	err = q.MoveFolderItems(ctx, db.MoveFolderItemsParams{
		ToFolder: common.OptBytes(to), Shift: int64(shift), FromFolder: common.Bytes(from),
	})
	if err != nil {
		return fmt.Errorf("move folder items: %w", err)
	}
	return nil
}

// DeleteItems — удалить записи папки (и их строки поиска; поля, документы, картинки — каскадом).
func (r *Repo) DeleteItems(ctx context.Context, id common.ID) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	if err := q.DeleteFolderSearch(ctx, common.Bytes(id)); err != nil {
		return fmt.Errorf("delete folder search: %w", err)
	}
	if err := q.DeleteFolderItems(ctx, common.Bytes(id)); err != nil {
		return fmt.Errorf("delete folder items: %w", err)
	}
	return nil
}

func decode(id, blockID, parentID []byte, name string, sort int64) (folderModel.Folder, error) {
	fid, err := common.FromBytes(id)
	if err != nil {
		return folderModel.Folder{}, fmt.Errorf("folder id: %w", err)
	}
	bid, err := common.FromBytes(blockID)
	if err != nil {
		return folderModel.Folder{}, fmt.Errorf("folder block id: %w", err)
	}
	pid, err := common.OptFromBytes(parentID)
	if err != nil {
		return folderModel.Folder{}, fmt.Errorf("folder parent id: %w", err)
	}
	return folderModel.Folder{ID: fid, BlockID: bid, ParentID: pid, Name: name, Sort: int(sort)}, nil
}
