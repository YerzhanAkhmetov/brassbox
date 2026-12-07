package folder

import (
	"context"

	"brassbox/internal/domain/common"
	folderModel "brassbox/internal/domain/folder/model"
)

// txI — транзакция в context (storage.TxManager).
type txI interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// foldersI — доменный сервис папок.
type foldersI interface {
	List(ctx context.Context, blockID common.ID) ([]folderModel.Folder, error)
	Get(ctx context.Context, id common.ID) (folderModel.Folder, error)
	Create(ctx context.Context, blockID common.ID, parentID *common.ID, name string) (folderModel.Folder, error)
	Rename(ctx context.Context, id common.ID, name string) (folderModel.Folder, error)
	Move(ctx context.Context, id common.ID, parentID *common.ID, index int) error
	Content(ctx context.Context, id common.ID) (items, folders int, err error)
	Delete(ctx context.Context, id common.ID, mode string, target *common.ID) error
}

// backupI — автокопия открытой базы (service/vault).
type backupI interface {
	Backup(ctx context.Context) (string, error)
}
