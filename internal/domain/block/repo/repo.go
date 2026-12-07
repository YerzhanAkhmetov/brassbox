// Package repo — блоки в SQLite (запросы sqlc: storage/queries/block.sql).
package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	"brassbox/internal/errs"
	"brassbox/internal/storage"
	"brassbox/internal/storage/db"
)

// Querier — база или транзакция из context (storage.TxManager.Q).
type Querier interface {
	Q(ctx context.Context) (storage.DBTX, error)
}

// Repo — блоки.
type Repo struct {
	q Querier
}

// New — repo блоков.
func New(q Querier) *Repo {
	return &Repo{q: q}
}

func (r *Repo) queries(ctx context.Context) (*db.Queries, error) {
	conn, err := r.q.Q(ctx)
	if err != nil {
		return nil, err
	}
	return db.New(conn), nil
}

// List — все блоки по порядку, с числом записей.
func (r *Repo) List(ctx context.Context) ([]blockModel.Block, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListBlocks(ctx)
	if err != nil {
		return nil, fmt.Errorf("list blocks: %w", err)
	}
	out := make([]blockModel.Block, 0, len(rows))
	for _, row := range rows {
		b, err := decode(db.Block{
			ID: row.ID, Name: row.Name, Icon: row.Icon, Color: row.Color, Kind: row.Kind,
			Sort: row.Sort, IsSystem: row.IsSystem, Settings: row.Settings, CreatedAt: row.CreatedAt,
		})
		if err != nil {
			return nil, err
		}
		b.ItemCount = int(row.ItemCount)
		out = append(out, b)
	}
	return out, nil
}

// Get — блок по id (errs.ObjectNotFound).
func (r *Repo) Get(ctx context.Context, id common.ID) (blockModel.Block, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return blockModel.Block{}, err
	}
	row, err := q.GetBlock(ctx, common.Bytes(id))
	if errors.Is(err, sql.ErrNoRows) {
		return blockModel.Block{}, errs.ObjectNotFound
	}
	if err != nil {
		return blockModel.Block{}, fmt.Errorf("get block: %w", err)
	}
	return decode(db.Block{
		ID: row.ID, Name: row.Name, Icon: row.Icon, Color: row.Color, Kind: row.Kind,
		Sort: row.Sort, IsSystem: row.IsSystem, Settings: row.Settings, CreatedAt: row.CreatedAt,
	})
}

// NameTaken — есть ли другой блок с таким нормализованным именем.
func (r *Repo) NameTaken(ctx context.Context, nameNorm string, except common.ID) (bool, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return false, err
	}
	n, err := q.BlockNameTaken(ctx, db.BlockNameTakenParams{NameNorm: nameNorm, ID: common.Bytes(except)})
	if err != nil {
		return false, fmt.Errorf("block name taken: %w", err)
	}
	return n > 0, nil
}

// MaxSort — наибольший sort (0 — блоков нет).
func (r *Repo) MaxSort(ctx context.Context) (int, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return 0, err
	}
	n, err := q.MaxBlockSort(ctx)
	if err != nil {
		return 0, fmt.Errorf("max block sort: %w", err)
	}
	return int(n), nil
}

// Create — новый блок.
func (r *Repo) Create(ctx context.Context, b blockModel.Block) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	err = q.CreateBlock(ctx, db.CreateBlockParams{
		ID: common.Bytes(b.ID), Name: b.Name, NameNorm: common.Norm(b.Name), Icon: b.Icon,
		Color: int64(b.Color), Kind: b.Kind, Sort: int64(b.Sort), IsSystem: boolInt(b.IsSystem),
		Settings: b.Settings, CreatedAt: b.CreatedAt.UnixMilli(),
	})
	if err != nil {
		return fmt.Errorf("create block: %w", err)
	}
	return nil
}

// Update — имя, значок, цвет, настройки.
func (r *Repo) Update(ctx context.Context, b blockModel.Block) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	err = q.UpdateBlock(ctx, db.UpdateBlockParams{
		Name: b.Name, NameNorm: common.Norm(b.Name), Icon: b.Icon, Color: int64(b.Color),
		Settings: b.Settings, ID: common.Bytes(b.ID),
	})
	if err != nil {
		return fmt.Errorf("update block: %w", err)
	}
	return nil
}

// SetSort — позиция блока.
func (r *Repo) SetSort(ctx context.Context, id common.ID, sort int) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	if err := q.SetBlockSort(ctx, db.SetBlockSortParams{Sort: int64(sort), ID: common.Bytes(id)}); err != nil {
		return fmt.Errorf("set block sort: %w", err)
	}
	return nil
}

// Content — сколько в блоке записей и папок.
func (r *Repo) Content(ctx context.Context, id common.ID) (items, folders int, err error) {
	q, err := r.queries(ctx)
	if err != nil {
		return 0, 0, err
	}
	row, err := q.CountBlockContent(ctx, common.Bytes(id))
	if err != nil {
		return 0, 0, fmt.Errorf("count block content: %w", err)
	}
	return int(row.Items), int(row.Folders), nil
}

// Delete — удалить блок (его типы удалятся каскадом).
func (r *Repo) Delete(ctx context.Context, id common.ID) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	if err := q.DeleteBlock(ctx, common.Bytes(id)); err != nil {
		return fmt.Errorf("delete block: %w", err)
	}
	return nil
}

func decode(row db.Block) (blockModel.Block, error) {
	id, err := common.FromBytes(row.ID)
	if err != nil {
		return blockModel.Block{}, fmt.Errorf("block id: %w", err)
	}
	return blockModel.Block{
		ID: id, Name: row.Name, Icon: row.Icon, Color: int(row.Color), Kind: row.Kind,
		Sort: int(row.Sort), IsSystem: row.IsSystem == 1, Settings: row.Settings,
		CreatedAt: time.UnixMilli(row.CreatedAt),
	}, nil
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
