package vault

import (
	"context"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
)

// vaultI — открытое хранилище (service/vault).
type vaultI interface {
	Create(ctx context.Context, path string, master []byte, password string) error
	Close() error
}

// txI — транзакция в context (storage.TxManager).
type txI interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// blocksI — системные блоки новой базы.
type blocksI interface {
	CreateSystem(ctx context.Context, e blockModel.Edit, kind string) (blockModel.Block, error)
}

// typesI — типы новой базы.
type typesI interface {
	Create(ctx context.Context, blockID common.ID, blockKind string, e typeModel.Edit) (typeModel.Type, error)
	CreateBuiltin(ctx context.Context, blockID common.ID, blockKind string, e typeModel.Edit) (typeModel.Type, error)
}
