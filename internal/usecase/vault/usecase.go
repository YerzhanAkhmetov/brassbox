// Package vault — сценарии хранилища: создание новой базы с начальными данными.
package vault

import (
	"context"
	"errors"
	"os"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
	"brassbox/internal/domain/itemtype/preset"
)

// Usecase — хранилище.
type Usecase struct {
	vault  vaultI
	tx     txI
	blocks blocksI
	types  typesI
}

// New — сценарии хранилища.
func New(vault vaultI, tx txI, blocks blocksI, types typesI) *Usecase {
	return &Usecase{vault: vault, tx: tx, blocks: blocks, types: types}
}

// Create — новый файл базы, схема и начальные данные (в одной транзакции):
// блоки «Пароли» (Доступ, Сервис) и «Документация» (Документ, Проблема, Решение).
// Начальные данные не записались — база закрывается, файл удаляется (он только что создан нами).
func (u *Usecase) Create(ctx context.Context, path string, master []byte, password string) error {
	if err := u.vault.Create(ctx, path, master, password); err != nil {
		return err
	}
	if err := u.tx.Do(ctx, u.seed); err != nil {
		closeErr := u.vault.Close()
		rmErr := os.Remove(path)
		return errors.Join(err, closeErr, rmErr)
	}
	return nil
}

// seed — начальные данные новой базы.
func (u *Usecase) seed(ctx context.Context) error {
	pass, err := u.blocks.CreateSystem(ctx, blockModel.Edit{Name: "Пароли", Icon: "key", Color: 1}, common.KindFields)
	if err != nil {
		return err
	}
	docs, err := u.blocks.CreateSystem(ctx, blockModel.Edit{Name: "Документация", Icon: "note", Color: 6}, common.KindDoc)
	if err != nil {
		return err
	}
	for _, e := range []struct {
		block   blockModel.Block
		builtin bool
		edit    func() typeModel.Edit
	}{
		{pass, true, preset.Access},
		{pass, true, preset.Service},
		{docs, true, preset.Document},
		{docs, false, preset.Problem}, // готовые, но не встроенные: можно менять и удалить
		{docs, false, preset.Fix},
	} {
		create := u.types.Create
		if e.builtin {
			create = u.types.CreateBuiltin
		}
		if _, err := create(ctx, e.block.ID, e.block.Kind, e.edit()); err != nil {
			return err
		}
	}
	return nil
}
