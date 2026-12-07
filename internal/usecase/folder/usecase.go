// Package folder — сценарии папок. «Удалить со всем содержимым» — сначала автокопия.
package folder

import (
	"context"
	"fmt"
	"log/slog"

	"brassbox/internal/domain/common"
	folderModel "brassbox/internal/domain/folder/model"
)

// Usecase — папки.
type Usecase struct {
	tx      txI
	folders foldersI
	backup  backupI
	log     *slog.Logger
}

// New — сценарии папок. log — журнал (nil — slog.Default).
func New(tx txI, folders foldersI, backup backupI, log *slog.Logger) *Usecase {
	if log == nil {
		log = slog.Default()
	}
	return &Usecase{tx: tx, folders: folders, backup: backup, log: log}
}

// List — папки блока.
func (u *Usecase) List(ctx context.Context, blockID common.ID) ([]folderModel.Folder, error) {
	return u.folders.List(ctx, blockID)
}

// Create — новая папка.
func (u *Usecase) Create(ctx context.Context, blockID common.ID, parentID *common.ID, name string) (folderModel.Folder, error) {
	var f folderModel.Folder
	err := u.tx.Do(ctx, func(ctx context.Context) error {
		var err error
		f, err = u.folders.Create(ctx, blockID, parentID, name)
		return err
	})
	return f, err
}

// Rename — новое имя.
func (u *Usecase) Rename(ctx context.Context, id common.ID, name string) (folderModel.Folder, error) {
	var f folderModel.Folder
	err := u.tx.Do(ctx, func(ctx context.Context) error {
		var err error
		f, err = u.folders.Rename(ctx, id, name)
		return err
	})
	return f, err
}

// Move — в другую папку (nil — верхний уровень) на позицию index.
func (u *Usecase) Move(ctx context.Context, id common.ID, parentID *common.ID, index int) error {
	return u.tx.Do(ctx, func(ctx context.Context) error {
		return u.folders.Move(ctx, id, parentID, index)
	})
}

// Content — сколько записей и подпапок внутри (для окна «Удалить папку?»).
func (u *Usecase) Content(ctx context.Context, id common.ID) (items, folders int, err error) {
	return u.folders.Content(ctx, id)
}

// Delete — удалить папку (mode — folderModel.Delete*). Перед удалением верхней папки
// со всем содержимым — автокопия; не получилась — ничего не удаляем.
func (u *Usecase) Delete(ctx context.Context, id common.ID, mode string, target *common.ID) error {
	if mode == folderModel.DeleteAll {
		f, err := u.folders.Get(ctx, id)
		if err != nil {
			return err
		}
		items, folders, err := u.folders.Content(ctx, id)
		if err != nil {
			return err
		}
		if f.ParentID == nil && items+folders > 0 {
			// вне транзакции: VACUUM INTO в открытой транзакции не работает
			path, err := u.backup.Backup(ctx)
			if err != nil {
				return fmt.Errorf("backup before folder delete: %w", err)
			}
			u.log.Info("backup before folder delete", "folder", id, "items", items, "folders", folders, "backup", path)
		}
	}
	return u.tx.Do(ctx, func(ctx context.Context) error {
		return u.folders.Delete(ctx, id, mode, target)
	})
}
