package block

import (
	"context"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
)

// txI — транзакция в context (storage.TxManager).
type txI interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// blocksI — доменный сервис блоков.
type blocksI interface {
	List(ctx context.Context) ([]blockModel.Block, error)
	Create(ctx context.Context, e blockModel.Edit) (blockModel.Block, error)
	Update(ctx context.Context, id common.ID, e blockModel.Edit) (blockModel.Block, error)
	Reorder(ctx context.Context, ids []common.ID) error
	Delete(ctx context.Context, id common.ID) error
}

// typesI — доменный сервис типов (только встроенные типы нового блока).
type typesI interface {
	CreateBuiltin(ctx context.Context, blockID common.ID, blockKind string, e typeModel.Edit) (typeModel.Type, error)
}
