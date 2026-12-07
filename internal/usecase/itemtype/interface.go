package itemtype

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

// blocksI — блок типа (какие виды в нём разрешены).
type blocksI interface {
	Get(ctx context.Context, id common.ID) (blockModel.Block, error)
}

// typesI — доменный сервис типов.
type typesI interface {
	List(ctx context.Context, blockID common.ID) ([]typeModel.Type, error)
	Get(ctx context.Context, id common.ID) (typeModel.Type, error)
	Create(ctx context.Context, blockID common.ID, blockKind string, e typeModel.Edit) (typeModel.Type, error)
	Update(ctx context.Context, id common.ID, blockKind string, e typeModel.Edit) (typeModel.Type, error)
	Delete(ctx context.Context, id common.ID) error
}
