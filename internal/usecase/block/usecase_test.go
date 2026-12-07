package block_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	"brassbox/internal/errs"
	"brassbox/internal/testkit"
)

func edit(name string) blockModel.Edit {
	return blockModel.Edit{Name: name, Icon: "layers", Color: 3}
}

func TestCreate(t *testing.T) {
	cases := []struct {
		name string
		edit blockModel.Edit
		err  error
	}{
		// ---- можно ----
		{"обычный", edit("Банк"), nil},
		{"200 символов", edit(strings.Repeat("я", 200)), nil},
		{"настройки — JSON-объект", blockModel.Edit{Name: "Банк", Icon: "key", Color: 8, Settings: `{"sort":"name"}`}, nil},
		// ---- имя ----
		{"пустое имя", edit("  "), errs.NameEmpty},
		{"201 символ", edit(strings.Repeat("я", 201)), errs.NameTooLong},
		{"повтор системного без учёта регистра", edit("пароли"), errs.NameTaken},
		{"повтор с пробелом и регистром", edit("ДОКУМЕНТАЦИЯ "), errs.NameTaken},
		// ---- значок, цвет, настройки ----
		{"значок не из списка", blockModel.Edit{Name: "Банк", Icon: "<img>", Color: 1}, errs.IconInvalid},
		{"цвет 0", blockModel.Edit{Name: "Банк", Icon: "key", Color: 0}, errs.ColorInvalid},
		{"цвет 9", blockModel.Edit{Name: "Банк", Icon: "key", Color: 9}, errs.ColorInvalid},
		{"настройки не JSON", blockModel.Edit{Name: "Банк", Icon: "key", Color: 1, Settings: "{"}, errs.SettingsInvalid},
		{"настройки — массив", blockModel.Edit{Name: "Банк", Icon: "key", Color: 1, Settings: "[1]"}, errs.SettingsInvalid},
		{"настройки — null", blockModel.Edit{Name: "Банк", Icon: "key", Color: 1, Settings: "null"}, errs.SettingsInvalid},
		{"настройки больше 4 КБ", blockModel.Edit{Name: "Банк", Icon: "key", Color: 1, Settings: `{"a":"` + strings.Repeat("x", 4<<10) + `"}`}, errs.SettingsInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := testkit.New(t)
			ctx := context.Background()
			b, err := e.BlockUC.Create(ctx, c.edit)
			if c.err != nil {
				require.ErrorIs(t, err, c.err)
				assert.Equal(t, 2, e.Count(t, "SELECT count(*) FROM block"), "ничего не создано")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, common.KindMixed, b.Kind)
			assert.False(t, b.IsSystem)
			assert.Equal(t, 3, b.Sort, "в конце списка")

			types, err := e.TypeUC.List(ctx, b.ID)
			require.NoError(t, err)
			require.Len(t, types, 2, "встроенные Доступ + Документ")
			assert.Equal(t, "Доступ", types[0].Name)
			assert.Equal(t, common.KindFields, types[0].Kind)
			assert.Equal(t, "Документ", types[1].Name)
			assert.Equal(t, common.KindDoc, types[1].Kind)
			assert.True(t, types[0].IsSystem && types[1].IsSystem)
		})
	}
}

// TestCreateYo — «ё» и «е» в имени блока — одно имя.
func TestCreateYo(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	_, err := e.BlockUC.Create(ctx, edit("Ёлка"))
	require.NoError(t, err)
	_, err = e.BlockUC.Create(ctx, edit("елка"))
	assert.ErrorIs(t, err, errs.NameTaken)
}

func TestCreateSettingsDefault(t *testing.T) {
	e := testkit.New(t)
	b, err := e.BlockUC.Create(context.Background(), edit("Банк"))
	require.NoError(t, err)
	assert.Equal(t, "{}", b.Settings)
}

func TestUpdate(t *testing.T) {
	cases := []struct {
		name  string
		block string // "" — свой блок «Банк»
		edit  blockModel.Edit
		err   error
	}{
		{"свой: переименовать", "", edit("Работа"), nil},
		{"свой: тот же, другой регистр", "", edit("БАНК"), nil},
		{"свой: имя системного", "", edit("Пароли"), errs.NameTaken},
		{"системный: значок и цвет", "Пароли", blockModel.Edit{Name: "Пароли", Icon: "lock", Color: 5}, nil},
		{"системный: переименовать", "Пароли", edit("Секреты"), errs.BlockSystem},
		{"системный: имя с пробелами — то же имя", "Пароли", blockModel.Edit{Name: " Пароли ", Icon: "key", Color: 1}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := testkit.New(t)
			ctx := context.Background()
			own, err := e.BlockUC.Create(ctx, edit("Банк"))
			require.NoError(t, err)
			id := own.ID
			if c.block != "" {
				id = e.BlockID(t, c.block)
			}
			got, err := e.BlockUC.Update(ctx, id, c.edit)
			require.ErrorIs(t, err, c.err)
			if c.err == nil {
				assert.Equal(t, strings.TrimSpace(c.edit.Name), got.Name)
				assert.Equal(t, c.edit.Icon, got.Icon)
			}
		})
	}
}

func TestReorder(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	own, err := e.BlockUC.Create(ctx, edit("Банк"))
	require.NoError(t, err)
	pass, docs := e.BlockID(t, "Пароли"), e.BlockID(t, "Документация")

	require.NoError(t, e.BlockUC.Reorder(ctx, []common.ID{own.ID, docs, pass}))
	list, err := e.BlockUC.List(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"Банк", "Документация", "Пароли"}, []string{list[0].Name, list[1].Name, list[2].Name})

	for name, ids := range map[string][]common.ID{
		"не все":   {own.ID, docs},
		"повтор":   {own.ID, docs, docs},
		"чужой id": {own.ID, docs, common.NewID()},
	} {
		assert.ErrorIs(t, e.BlockUC.Reorder(ctx, ids), errs.OrderMismatch, name)
	}
}

func TestDelete(t *testing.T) {
	cases := []struct {
		name string
		prep func(t *testing.T, e *testkit.Env, own common.ID) common.ID // что удаляем
		err  error
	}{
		{"свой пустой", func(_ *testing.T, _ *testkit.Env, own common.ID) common.ID { return own }, nil},
		{"системный", func(t *testing.T, e *testkit.Env, _ common.ID) common.ID {
			return e.BlockID(t, "Документация")
		}, errs.BlockSystem},
		{"с папкой", func(t *testing.T, e *testkit.Env, own common.ID) common.ID {
			_, err := e.FolderUC.Create(context.Background(), own, nil, "Папка")
			require.NoError(t, err)
			return own
		}, errs.BlockNotEmpty},
		{"с записью без папки", func(t *testing.T, e *testkit.Env, own common.ID) common.ID {
			e.Item(t, own, nil, e.TypeID(t, own, "Доступ"), "Почта", "")
			return own
		}, errs.BlockNotEmpty},
		{"нет такого", func(*testing.T, *testkit.Env, common.ID) common.ID { return common.NewID() }, errs.ObjectNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := testkit.New(t)
			ctx := context.Background()
			own, err := e.BlockUC.Create(ctx, edit("Банк"))
			require.NoError(t, err)
			id := c.prep(t, e, own.ID)

			err = e.BlockUC.Delete(ctx, id)
			require.ErrorIs(t, err, c.err)
			if c.err == nil {
				assert.Zero(t, e.Count(t, "SELECT count(*) FROM block WHERE id = ?", common.Bytes(id)))
				assert.Zero(t, e.Count(t, "SELECT count(*) FROM item_type WHERE block_id = ?", common.Bytes(id)), "типы удалены вместе с блоком")
			} else {
				assert.Equal(t, 3, e.Count(t, "SELECT count(*) FROM block"))
			}
		})
	}
}

// TestListItemCount — в списке блоков число записей.
func TestListItemCount(t *testing.T) {
	e := testkit.New(t)
	pass := e.BlockID(t, "Пароли")
	access := e.TypeID(t, pass, "Доступ")
	e.Item(t, pass, nil, access, "Почта", "")
	e.Item(t, pass, nil, access, "Банк", "")

	list, err := e.BlockUC.List(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, list[0].ItemCount)
	assert.Equal(t, 0, list[1].ItemCount)
}
