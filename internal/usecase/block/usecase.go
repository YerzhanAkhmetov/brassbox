// Package block — сценарии блоков: каждый — одна транзакция.
package block

import (
	"context"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	"brassbox/internal/domain/itemtype/preset"
)

// Usecase — блоки.
type Usecase struct {
	tx     txI
	blocks blocksI
	types  typesI
}

// New — сценарии блоков.
func New(tx txI, blocks blocksI, types typesI) *Usecase {
	return &Usecase{tx: tx, blocks: blocks, types: types}
}

// List — блоки по порядку, с числом записей.
func (u *Usecase) List(ctx context.Context) ([]blockModel.Block, error) {
	return u.blocks.List(ctx)
}

// Create — свой блок + встроенные «Доступ» и «Документ».
func (u *Usecase) Create(ctx context.Context, e blockModel.Edit) (blockModel.Block, error) {
	var b blockModel.Block
	err := u.tx.Do(ctx, func(ctx context.Context) error {
		var err error
		if b, err = u.blocks.Create(ctx, e); err != nil {
			return err
		}
		if _, err := u.types.CreateBuiltin(ctx, b.ID, b.Kind, preset.Access()); err != nil {
			return err
		}
		_, err = u.types.CreateBuiltin(ctx, b.ID, b.Kind, preset.Document())
		return err
	})
	return b, err
}

// Update — имя, значок, цвет, настройки.
func (u *Usecase) Update(ctx context.Context, id common.ID, e blockModel.Edit) (blockModel.Block, error) {
	var b blockModel.Block
	err := u.tx.Do(ctx, func(ctx context.Context) error {
		var err error
		b, err = u.blocks.Update(ctx, id, e)
		return err
	})
	return b, err
}

// Reorder — новый порядок всех блоков.
func (u *Usecase) Reorder(ctx context.Context, ids []common.ID) error {
	return u.tx.Do(ctx, func(ctx context.Context) error {
		return u.blocks.Reorder(ctx, ids)
	})
}

// Delete — удалить свой пустой блок.
func (u *Usecase) Delete(ctx context.Context, id common.ID) error {
	return u.tx.Do(ctx, func(ctx context.Context) error {
		return u.blocks.Delete(ctx, id)
	})
}
