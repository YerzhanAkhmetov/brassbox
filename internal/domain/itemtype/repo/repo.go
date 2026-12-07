// Package repo — типы записей в SQLite (storage/queries/itemtype.sql).
//
// Окружения и поля по умолчанию лежат в type_section / type_field: каждое окружение — строка
// type_section с одинаковым набором полей (как новая запись в макете, app.html:2033);
// без окружений — одна type_section с пустым именем.
package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
	"brassbox/internal/errs"
	"brassbox/internal/storage"
	"brassbox/internal/storage/db"
)

// Querier — база или транзакция из context (storage.TxManager.Q).
type Querier interface {
	Q(ctx context.Context) (storage.DBTX, error)
}

// Repo — типы записей.
type Repo struct {
	q Querier
}

// New — repo типов.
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

// List — типы блока по порядку, с окружениями и полями.
func (r *Repo) List(ctx context.Context, blockID common.ID) ([]typeModel.Type, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return nil, err
	}
	bid := common.Bytes(blockID)
	rows, err := q.ListTypes(ctx, bid)
	if err != nil {
		return nil, fmt.Errorf("list types: %w", err)
	}
	sections, err := q.ListTypeSections(ctx, bid)
	if err != nil {
		return nil, fmt.Errorf("list type sections: %w", err)
	}
	fields, err := q.ListTypeFields(ctx, bid)
	if err != nil {
		return nil, fmt.Errorf("list type fields: %w", err)
	}

	// поля — из первой секции типа (во всех секциях одинаковые)
	firstSection := map[string]string{} // type id → id первой секции
	envs := map[string][]string{}
	for _, s := range sections {
		tid := string(s.TypeID)
		if _, ok := firstSection[tid]; !ok {
			firstSection[tid] = string(s.ID)
		}
		if s.Name != "" {
			envs[tid] = append(envs[tid], s.Name)
		}
	}
	bySection := map[string][]typeModel.Field{}
	for _, f := range fields {
		sid := string(f.TypeSectionID)
		bySection[sid] = append(bySection[sid], typeModel.Field{Label: f.Label, Kind: f.Kind})
	}

	out := make([]typeModel.Type, 0, len(rows))
	for _, row := range rows {
		t, err := decode(row)
		if err != nil {
			return nil, err
		}
		t.Envs = envs[string(row.ID)]
		t.Fields = bySection[firstSection[string(row.ID)]]
		out = append(out, t)
	}
	return out, nil
}

// Get — тип по id с окружениями и полями (errs.ObjectNotFound).
func (r *Repo) Get(ctx context.Context, id common.ID) (typeModel.Type, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return typeModel.Type{}, err
	}
	row, err := q.GetType(ctx, common.Bytes(id))
	if errors.Is(err, sql.ErrNoRows) {
		return typeModel.Type{}, errs.ObjectNotFound
	}
	if err != nil {
		return typeModel.Type{}, fmt.Errorf("get type: %w", err)
	}
	t, err := decode(row)
	if err != nil {
		return typeModel.Type{}, err
	}
	list, err := r.List(ctx, t.BlockID)
	if err != nil {
		return typeModel.Type{}, err
	}
	for _, x := range list {
		if x.ID == id {
			return x, nil
		}
	}
	return typeModel.Type{}, errs.ObjectNotFound
}

// MaxSort — наибольший sort типов блока.
func (r *Repo) MaxSort(ctx context.Context, blockID common.ID) (int, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return 0, err
	}
	n, err := q.MaxTypeSort(ctx, common.Bytes(blockID))
	if err != nil {
		return 0, fmt.Errorf("max type sort: %w", err)
	}
	return int(n), nil
}

// Create — новый тип с окружениями и полями.
func (r *Repo) Create(ctx context.Context, t typeModel.Type) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	err = q.CreateType(ctx, db.CreateTypeParams{
		ID: common.Bytes(t.ID), BlockID: common.Bytes(t.BlockID), Name: t.Name, Icon: t.Icon,
		Color: int64(t.Color), Kind: t.Kind, Template: t.Template, HasStatus: boolInt(t.HasStatus),
		IsSystem: boolInt(t.IsSystem), Sort: int64(t.Sort),
	})
	if err != nil {
		return fmt.Errorf("create type: %w", err)
	}
	return writeSections(ctx, q, t)
}

// Update — всё, кроме блока, «встроенный» и порядка; окружения и поля пишутся заново.
func (r *Repo) Update(ctx context.Context, t typeModel.Type) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	err = q.UpdateType(ctx, db.UpdateTypeParams{
		Name: t.Name, Icon: t.Icon, Color: int64(t.Color), Kind: t.Kind, Template: t.Template,
		HasStatus: boolInt(t.HasStatus), ID: common.Bytes(t.ID),
	})
	if err != nil {
		return fmt.Errorf("update type: %w", err)
	}
	if err := q.DeleteTypeSections(ctx, common.Bytes(t.ID)); err != nil {
		return fmt.Errorf("delete type sections: %w", err)
	}
	return writeSections(ctx, q, t)
}

// writeSections — окружения (или одна безымянная секция) с полями. У страницы секций нет.
func writeSections(ctx context.Context, q *db.Queries, t typeModel.Type) error {
	if t.Kind != common.KindFields {
		return nil
	}
	names := t.Envs
	if len(names) == 0 {
		names = []string{""}
	}
	for i, name := range names {
		sid := common.NewID()
		err := q.CreateTypeSection(ctx, db.CreateTypeSectionParams{
			ID: common.Bytes(sid), TypeID: common.Bytes(t.ID), Name: name, Sort: int64(i + 1),
		})
		if err != nil {
			return fmt.Errorf("create type section: %w", err)
		}
		for j, f := range t.Fields {
			err := q.CreateTypeField(ctx, db.CreateTypeFieldParams{
				ID: common.Bytes(common.NewID()), TypeSectionID: common.Bytes(sid),
				Label: f.Label, Kind: f.Kind, Sort: int64(j + 1),
			})
			if err != nil {
				return fmt.Errorf("create type field: %w", err)
			}
		}
	}
	return nil
}

// CountItems — сколько записей этого типа.
func (r *Repo) CountItems(ctx context.Context, id common.ID) (int, error) {
	q, err := r.queries(ctx)
	if err != nil {
		return 0, err
	}
	n, err := q.CountTypeItems(ctx, common.Bytes(id))
	if err != nil {
		return 0, fmt.Errorf("count type items: %w", err)
	}
	return int(n), nil
}

// ReassignItems — записи типа from → тип to; статус: есть у нового типа — «Открыто», если не было; нет — убрать.
func (r *Repo) ReassignItems(ctx context.Context, from, to common.ID, toHasStatus bool) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	err = q.ReassignTypeItems(ctx, db.ReassignTypeItemsParams{
		ToType: common.Bytes(to), HasStatus: boolInt(toHasStatus), FromType: common.Bytes(from),
	})
	if err != nil {
		return fmt.Errorf("reassign type items: %w", err)
	}
	return nil
}

// OpenItemsStatus — записям типа без статуса поставить «Открыто» (у типа включили статус).
func (r *Repo) OpenItemsStatus(ctx context.Context, id common.ID) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	if err := q.OpenTypeItemsStatus(ctx, common.Bytes(id)); err != nil {
		return fmt.Errorf("open type items status: %w", err)
	}
	return nil
}

// Delete — удалить тип (окружения и поля — каскадом). Записей у него быть не должно.
func (r *Repo) Delete(ctx context.Context, id common.ID) error {
	q, err := r.queries(ctx)
	if err != nil {
		return err
	}
	if err := q.DeleteType(ctx, common.Bytes(id)); err != nil {
		return fmt.Errorf("delete type: %w", err)
	}
	return nil
}

func decode(row db.ItemType) (typeModel.Type, error) {
	id, err := common.FromBytes(row.ID)
	if err != nil {
		return typeModel.Type{}, fmt.Errorf("type id: %w", err)
	}
	bid, err := common.FromBytes(row.BlockID)
	if err != nil {
		return typeModel.Type{}, fmt.Errorf("type block id: %w", err)
	}
	return typeModel.Type{
		ID: id, BlockID: bid, Name: row.Name, Icon: row.Icon, Color: int(row.Color), Kind: row.Kind,
		Template: row.Template, HasStatus: row.HasStatus == 1, IsSystem: row.IsSystem == 1, Sort: int(row.Sort),
	}, nil
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
