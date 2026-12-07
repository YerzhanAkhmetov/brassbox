package itemtype_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
	"brassbox/internal/errs"
	"brassbox/internal/testkit"
)

func fields(name string, envs []string, f ...typeModel.Field) typeModel.Edit {
	return typeModel.Edit{Name: name, Icon: "server", Color: 4, Kind: common.KindFields, Envs: envs, Fields: f}
}

func doc(name, tpl string, status bool) typeModel.Edit {
	return typeModel.Edit{Name: name, Icon: "note", Color: 6, Kind: common.KindDoc, Template: tpl, HasStatus: status}
}

func TestCreate(t *testing.T) {
	cases := []struct {
		name   string
		block  string // "" — свой блок
		edit   typeModel.Edit
		err    error
		envs   []string
		fields []typeModel.Field
	}{
		// ---- вид и блок ----
		{"Пароли: поля", "Пароли", fields("Сервер", nil, typeModel.Field{Label: "Хост", Kind: "text"}), nil, nil, []typeModel.Field{{Label: "Хост", Kind: "text"}}},
		{"Пароли: страница — нельзя", "Пароли", doc("Заметка", "", false), errs.KindNotAllowed, nil, nil},
		{"Документация: поля — нельзя", "Документация", fields("Сервер", nil), errs.KindNotAllowed, nil, nil},
		{"Документация: страница", "Документация", doc("Инструкция", "<p>шаги</p>", true), nil, nil, nil},
		{"свой блок: поля", "", fields("Сервер", nil), nil, nil, nil},
		{"свой блок: страница", "", doc("Заметка", "", false), nil, nil, nil},
		{"вид не из списка", "", typeModel.Edit{Name: "X", Icon: "key", Color: 1, Kind: "card"}, errs.KindNotAllowed, nil, nil},
		// ---- окружения и поля ----
		{"окружения и поля", "", fields("Сервис", []string{" Тест ", "", "Прод"}, typeModel.Field{Label: "URL", Kind: "url"}, typeModel.Field{Label: "  ", Kind: "text"}, typeModel.Field{Label: "Токен", Kind: "password"}),
			nil, []string{"Тест", "Прод"}, []typeModel.Field{{Label: "URL", Kind: "url"}, {Label: "Токен", Kind: "password"}}},
		{"повтор окружения без учёта регистра", "", fields("Сервис", []string{"Тест", "тест"}), errs.EnvDuplicate, nil, nil},
		{"повтор окружения с ё", "", fields("Сервис", []string{"Ёлка", "елка"}), errs.EnvDuplicate, nil, nil},
		{"вид поля не из списка", "", fields("Сервис", nil, typeModel.Field{Label: "Карта", Kind: "card"}), errs.FieldKind, nil, nil},
		{"название поля 201 символ", "", fields("Сервис", nil, typeModel.Field{Label: strings.Repeat("я", 201), Kind: "text"}), errs.NameTooLong, nil, nil},
		{"окружение 201 символ", "", fields("Сервис", []string{strings.Repeat("я", 201)}), errs.NameTooLong, nil, nil},
		// ---- поля против страницы ----
		{"поля с заготовкой", "", typeModel.Edit{Name: "X", Icon: "key", Color: 1, Kind: common.KindFields, Template: "<p>x</p>"}, errs.TypeFieldsDoc, nil, nil},
		{"поля со статусом", "", typeModel.Edit{Name: "X", Icon: "key", Color: 1, Kind: common.KindFields, HasStatus: true}, errs.TypeFieldsDoc, nil, nil},
		{"страница с окружениями", "", typeModel.Edit{Name: "X", Icon: "key", Color: 1, Kind: common.KindDoc, Envs: []string{"Тест"}}, errs.TypeFieldsDoc, nil, nil},
		{"страница с полями", "", typeModel.Edit{Name: "X", Icon: "key", Color: 1, Kind: common.KindDoc, Fields: []typeModel.Field{{Label: "A", Kind: "text"}}}, errs.TypeFieldsDoc, nil, nil},
		{"заготовка больше 5 МБ", "", doc("Большой", strings.Repeat("x", 5<<20+1), false), errs.TemplateTooBig, nil, nil},
		// ---- общие проверки ----
		{"пустое имя", "", fields(" ", nil), errs.NameEmpty, nil, nil},
		{"значок", "", typeModel.Edit{Name: "X", Icon: "nope", Color: 1, Kind: common.KindDoc}, errs.IconInvalid, nil, nil},
		{"цвет", "", typeModel.Edit{Name: "X", Icon: "key", Color: 99, Kind: common.KindDoc}, errs.ColorInvalid, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := testkit.New(t)
			ctx := context.Background()
			own, err := e.BlockUC.Create(ctx, blockModel.Edit{Name: "Свой", Icon: "layers", Color: 2})
			require.NoError(t, err)
			bid := own.ID
			if c.block != "" {
				bid = e.BlockID(t, c.block)
			}
			before := e.Count(t, "SELECT count(*) FROM item_type")

			got, err := e.TypeUC.Create(ctx, bid, c.edit)
			require.ErrorIs(t, err, c.err)
			if c.err != nil {
				assert.Equal(t, before, e.Count(t, "SELECT count(*) FROM item_type"), "ничего не создано")
				return
			}
			assert.False(t, got.IsSystem)
			back, err := e.TypeUC.Get(ctx, got.ID)
			require.NoError(t, err)
			assert.Equal(t, c.edit.Kind, back.Kind)
			assert.Equal(t, c.envs, back.Envs)
			assert.Equal(t, c.fields, back.Fields)
			assert.Equal(t, c.edit.Template, back.Template)
			assert.Equal(t, c.edit.HasStatus, back.HasStatus)
		})
	}
}

func TestUpdate(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	pass, docs := e.BlockID(t, "Пароли"), e.BlockID(t, "Документация")
	access := e.TypeID(t, pass, "Доступ")

	t.Run("встроенный: переименовать и поля — можно", func(t *testing.T) {
		got, err := e.TypeUC.Update(ctx, access, fields("Вход", []string{"Тест"}, typeModel.Field{Label: "Логин", Kind: "text"}))
		require.NoError(t, err)
		assert.Equal(t, "Вход", got.Name)
		back, err := e.TypeUC.Get(ctx, access)
		require.NoError(t, err)
		assert.Equal(t, []string{"Тест"}, back.Envs)
		assert.Equal(t, []typeModel.Field{{Label: "Логин", Kind: "text"}}, back.Fields)
		assert.True(t, back.IsSystem)
	})

	t.Run("встроенный: сменить вид — нельзя", func(t *testing.T) {
		own, err := e.BlockUC.Create(ctx, blockModel.Edit{Name: "Свой", Icon: "layers", Color: 2})
		require.NoError(t, err)
		_, err = e.TypeUC.Update(ctx, e.TypeID(t, own.ID, "Доступ"), doc("Доступ", "", false))
		assert.ErrorIs(t, err, errs.TypeBuiltin)
	})

	t.Run("свой с записями: сменить вид — нельзя", func(t *testing.T) {
		own, err := e.BlockUC.Create(ctx, blockModel.Edit{Name: "Свой-2", Icon: "layers", Color: 2})
		require.NoError(t, err)
		typ, err := e.TypeUC.Create(ctx, own.ID, fields("Сервер", nil))
		require.NoError(t, err)
		e.Item(t, own.ID, nil, typ.ID, "srv-1", "")
		_, err = e.TypeUC.Update(ctx, typ.ID, doc("Сервер", "", false))
		assert.ErrorIs(t, err, errs.TypeKindLocked)
	})

	t.Run("свой без записей: сменить вид — можно, поля и окружения убраны", func(t *testing.T) {
		own, err := e.BlockUC.Create(ctx, blockModel.Edit{Name: "Свой-3", Icon: "layers", Color: 2})
		require.NoError(t, err)
		typ, err := e.TypeUC.Create(ctx, own.ID, fields("Сервер", []string{"Тест"}, typeModel.Field{Label: "Хост", Kind: "text"}))
		require.NoError(t, err)
		got, err := e.TypeUC.Update(ctx, typ.ID, doc("Сервер", "<p>x</p>", true))
		require.NoError(t, err)
		assert.Equal(t, common.KindDoc, got.Kind)
		back, err := e.TypeUC.Get(ctx, typ.ID)
		require.NoError(t, err)
		assert.Empty(t, back.Envs)
		assert.Empty(t, back.Fields)
		assert.Zero(t, e.Count(t, "SELECT count(*) FROM type_section WHERE type_id = ?", common.Bytes(typ.ID)))
	})

	t.Run("в Паролях сменить на страницу — нельзя", func(t *testing.T) {
		typ, err := e.TypeUC.Create(ctx, pass, fields("Git", nil))
		require.NoError(t, err)
		_, err = e.TypeUC.Update(ctx, typ.ID, doc("Git", "", false))
		assert.ErrorIs(t, err, errs.KindNotAllowed)
	})

	t.Run("включили статус — записи без статуса стали «Открыто»", func(t *testing.T) {
		fix := e.TypeID(t, docs, "Решение")
		item := e.Item(t, docs, nil, fix, "Починить вход", "")
		_, err := e.TypeUC.Update(ctx, fix, doc("Решение", "", true))
		require.NoError(t, err)
		assert.Equal(t, "open", e.ItemOf(t, item).Status.String)

		// выключили — статус остаётся (не показывается), данные не теряем
		_, err = e.TypeUC.Update(ctx, fix, doc("Решение", "", false))
		require.NoError(t, err)
		assert.Equal(t, "open", e.ItemOf(t, item).Status.String)
	})

	t.Run("нет такого", func(t *testing.T) {
		_, err := e.TypeUC.Update(ctx, common.NewID(), fields("X", nil))
		assert.ErrorIs(t, err, errs.ObjectNotFound)
	})
}

func TestDelete(t *testing.T) {
	cases := []struct {
		name     string
		block    string
		typ      string // удаляемый тип; "" — свой новый тип (fields)
		status   string // статус записи до удаления
		err      error
		toType   string // куда ушла запись
		toStatus string // статус после ("" — NULL)
	}{
		{"встроенный", "Пароли", "Доступ", "", errs.TypeBuiltin, "", ""},
		{"встроенный Сервис", "Пароли", "Сервис (.env)", "", errs.TypeBuiltin, "", ""},
		{"свой с полями → Доступ", "Пароли", "", "", nil, "Доступ", ""},
		{"Проблема (со статусом) → Документ (без статуса)", "Документация", "Проблема", "done", nil, "Документ", ""},
		{"Решение → Документ", "Документация", "Решение", "", nil, "Документ", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := testkit.New(t)
			ctx := context.Background()
			bid := e.BlockID(t, c.block)
			var tid common.ID
			if c.typ == "" {
				typ, err := e.TypeUC.Create(ctx, bid, fields("Сервер", []string{"Тест"}, typeModel.Field{Label: "Хост", Kind: "text"}))
				require.NoError(t, err)
				tid = typ.ID
			} else {
				tid = e.TypeID(t, bid, c.typ)
			}
			item := e.Item(t, bid, nil, tid, "Запись", c.status)

			err := e.TypeUC.Delete(ctx, tid)
			require.ErrorIs(t, err, c.err)
			if c.err != nil {
				assert.Equal(t, tid, e.ItemOf(t, item).TypeID)
				return
			}
			row := e.ItemOf(t, item)
			assert.Equal(t, e.TypeID(t, bid, c.toType), row.TypeID)
			assert.Equal(t, c.toStatus, row.Status.String)
			assert.Equal(t, 1, e.Count(t, "SELECT count(*) FROM field"), "данные записи целы")
			assert.Zero(t, e.Count(t, "SELECT count(*) FROM item_type WHERE id = ?", common.Bytes(tid)))
			assert.Zero(t, e.Count(t, "SELECT count(*) FROM type_section WHERE type_id = ?", common.Bytes(tid)))
		})
	}
}

// TestDeleteToStatusType — запись уходит в тип со статусом: без статуса — «Открыто».
func TestDeleteToStatusType(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	docs := e.BlockID(t, "Документация")
	// встроенный Документ получает статус — теперь он «тип со статусом»
	_, err := e.TypeUC.Update(ctx, e.TypeID(t, docs, "Документ"), doc("Документ", "", true))
	require.NoError(t, err)
	fix := e.TypeID(t, docs, "Решение")
	item := e.Item(t, docs, nil, fix, "Шаги", "")

	require.NoError(t, e.TypeUC.Delete(ctx, fix))
	assert.Equal(t, "open", e.ItemOf(t, item).Status.String)
}
