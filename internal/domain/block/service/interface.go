package service

import (
	"context"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
)

// repoI — порт: хранение блоков (repo.Repo).
type repoI interface {
	List(ctx context.Context) ([]blockModel.Block, error)
	Get(ctx context.Context, id common.ID) (blockModel.Block, error)
	NameTaken(ctx context.Context, nameNorm string, except common.ID) (bool, error)
	MaxSort(ctx context.Context) (int, error)
	Create(ctx context.Context, b blockModel.Block) error
	Update(ctx context.Context, b blockModel.Block) error
	SetSort(ctx context.Context, id common.ID, sort int) error
	Content(ctx context.Context, id common.ID) (items, folders int, err error)
	Delete(ctx context.Context, id common.ID) error
}
