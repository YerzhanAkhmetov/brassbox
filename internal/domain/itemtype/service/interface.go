package service

import (
	"context"

	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
)

// repoI — порт: хранение типов (repo.Repo).
type repoI interface {
	List(ctx context.Context, blockID common.ID) ([]typeModel.Type, error)
	Get(ctx context.Context, id common.ID) (typeModel.Type, error)
	MaxSort(ctx context.Context, blockID common.ID) (int, error)
	Create(ctx context.Context, t typeModel.Type) error
	Update(ctx context.Context, t typeModel.Type) error
	CountItems(ctx context.Context, id common.ID) (int, error)
	ReassignItems(ctx context.Context, from, to common.ID, toHasStatus bool) error
	OpenItemsStatus(ctx context.Context, id common.ID) error
	Delete(ctx context.Context, id common.ID) error
}
