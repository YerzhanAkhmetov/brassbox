// Package itemtype — сценарии типов записей: вид типа сверяется с блоком.
package itemtype

import (
	"context"

	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
)

// Usecase — типы записей.
type Usecase struct {
	tx     txI
	blocks blocksI
	types  typesI
}

// New — сценарии типов.
func New(tx txI, blocks blocksI, types typesI) *Usecase {
	return &Usecase{tx: tx, blocks: blocks, types: types}
}

// List — типы блока.
func (u *Usecase) List(ctx context.Context, blockID common.ID) ([]typeModel.Type, error) {
	return u.types.List(ctx, blockID)
}

// Get — тип с окружениями и полями.
func (u *Usecase) Get(ctx context.Context, id common.ID) (typeModel.Type, error) {
	return u.types.Get(ctx, id)
}

// Create — свой тип в блоке.
func (u *Usecase) Create(ctx context.Context, blockID common.ID, e typeModel.Edit) (typeModel.Type, error) {
	var t typeModel.Type
	err := u.tx.Do(ctx, func(ctx context.Context) error {
		b, err := u.blocks.Get(ctx, blockID)
		if err != nil {
			return err
		}
		t, err = u.types.Create(ctx, b.ID, b.Kind, e)
		return err
	})
	return t, err
}

// Update — правка типа.
func (u *Usecase) Update(ctx context.Context, id common.ID, e typeModel.Edit) (typeModel.Type, error) {
	var t typeModel.Type
	err := u.tx.Do(ctx, func(ctx context.Context) error {
		old, err := u.types.Get(ctx, id)
		if err != nil {
			return err
		}
		b, err := u.blocks.Get(ctx, old.BlockID)
		if err != nil {
			return err
		}
		t, err = u.types.Update(ctx, id, b.Kind, e)
		return err
	})
	return t, err
}

// Delete — удалить свой тип (записи — во встроенный тип того же вида).
func (u *Usecase) Delete(ctx context.Context, id common.ID) error {
	return u.tx.Do(ctx, func(ctx context.Context) error {
		return u.types.Delete(ctx, id)
	})
}
