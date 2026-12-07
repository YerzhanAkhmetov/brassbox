package service

import (
	"context"

	"brassbox/internal/domain/common"
	folderModel "brassbox/internal/domain/folder/model"
)

// repoI — порт: хранение папок (repo.Repo).
type repoI interface {
	List(ctx context.Context, blockID common.ID) ([]folderModel.Folder, error)
	Get(ctx context.Context, id common.ID) (folderModel.Folder, error)
	NameTaken(ctx context.Context, blockID common.ID, parentID *common.ID, nameNorm string, except common.ID) (bool, error)
	Create(ctx context.Context, f folderModel.Folder) error
	Rename(ctx context.Context, id common.ID, name string) error
	Place(ctx context.Context, id common.ID, parentID *common.ID, sort int) error
	Delete(ctx context.Context, id common.ID) error
	CountItems(ctx context.Context, id common.ID) (int, error)
	MaxItemSort(ctx context.Context, blockID common.ID, folderID *common.ID) (int, error)
	MoveItems(ctx context.Context, from common.ID, to *common.ID, shift int) error
	DeleteItems(ctx context.Context, id common.ID) error
}
