package folder_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	folderModel "brassbox/internal/domain/folder/model"
	"brassbox/internal/errs"
	"brassbox/internal/testkit"
	folderUsecase "brassbox/internal/usecase/folder"
)

// tree — Пароли: Работа › Mechta › link-pay, Работа › DMS; Личное. Возвращает id по имени.
func tree(t *testing.T, e *testkit.Env) (common.ID, map[string]common.ID) {
	t.Helper()
	ctx := context.Background()
	pass := e.BlockID(t, "Пароли")
	ids := map[string]common.ID{}
	mk := func(name string, parent *common.ID) {
		f, err := e.FolderUC.Create(ctx, pass, parent, name)
		require.NoError(t, err)
		ids[name] = f.ID
	}
	mk("Работа", nil)
	mk("Личное", nil)
	mk("Mechta", testkit.Ptr(ids["Работа"]))
	mk("DMS", testkit.Ptr(ids["Работа"]))
	mk("link-pay", testkit.Ptr(ids["Mechta"]))
	return pass, ids
}

func names(t *testing.T, e *testkit.Env, blockID common.ID, parent *common.ID) []string {
	t.Helper()
	list, err := e.FolderUC.List(context.Background(), blockID)
	require.NoError(t, err)
	out := []string{}
	for _, f := range list {
		if common.SameID(f.ParentID, parent) {
			out = append(out, f.Name)
		}
	}
	return out
}

func TestCreate(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	pass, ids := tree(t, e)
	docs := e.BlockID(t, "Документация")

	assert.Equal(t, []string{"Работа", "Личное"}, names(t, e, pass, nil), "по порядку создания")
	assert.Equal(t, []string{"Mechta", "DMS"}, names(t, e, pass, testkit.Ptr(ids["Работа"])))

	cases := []struct {
		name   string
		block  common.ID
		parent *common.ID
		title  string
		err    error
	}{
		{"повтор наверху без учёта регистра", pass, nil, "работа", errs.NameTaken},
		{"повтор внутри папки", pass, testkit.Ptr(ids["Работа"]), " mechta ", errs.NameTaken},
		{"то же имя в другой папке — можно", pass, testkit.Ptr(ids["Mechta"]), "DMS", nil},
		{"то же имя в другом блоке — можно", docs, nil, "Работа", nil},
		{"link-pay в Документации — своя папка", docs, nil, "link-pay", nil},
		{"родитель из другого блока", docs, testkit.Ptr(ids["Работа"]), "X", errs.FolderTarget},
		{"нет такого родителя", pass, testkit.Ptr(common.NewID()), "X", errs.FolderTarget},
		{"пустое имя", pass, nil, " ", errs.NameEmpty},
		{"регистр — одно имя", pass, nil, "ЛИЧНОЕ", errs.NameTaken},
		{"ё и е — одно имя", pass, testkit.Ptr(ids["Mechta"]), "Ёжик", nil},
		{"ё и е — повтор", pass, testkit.Ptr(ids["Mechta"]), "ежик", errs.NameTaken},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := e.FolderUC.Create(ctx, c.block, c.parent, c.title)
			assert.ErrorIs(t, err, c.err)
		})
	}
}

func TestRename(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	_, ids := tree(t, e)

	_, err := e.FolderUC.Rename(ctx, ids["Личное"], "Работа")
	assert.ErrorIs(t, err, errs.NameTaken)
	_, err = e.FolderUC.Rename(ctx, ids["Личное"], "ЛИЧНОЕ")
	assert.NoError(t, err, "своё же имя в другом регистре")
	f, err := e.FolderUC.Rename(ctx, ids["DMS"], "  Склад ")
	require.NoError(t, err)
	assert.Equal(t, "Склад", f.Name)
	_, err = e.FolderUC.Rename(ctx, common.NewID(), "X")
	assert.ErrorIs(t, err, errs.ObjectNotFound)
}

func TestMove(t *testing.T) {
	cases := []struct {
		name   string
		folder string
		parent string // "" — верхний уровень
		index  int
		err    error
		want   []string // папки нового родителя по порядку
	}{
		{"в себя", "Работа", "Работа", 0, errs.FolderCycle, nil},
		{"во вложенную", "Работа", "link-pay", 0, errs.FolderCycle, nil},
		{"наверх", "link-pay", "", 0, nil, []string{"link-pay", "Работа", "Личное"}},
		{"наверх в конец", "link-pay", "", 99, nil, []string{"Работа", "Личное", "link-pay"}},
		{"порядок среди соседей", "DMS", "Работа", 0, nil, []string{"DMS", "Mechta"}},
		{"в другую папку", "Личное", "Mechta", 1, nil, []string{"link-pay", "Личное"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := testkit.New(t)
			pass, ids := tree(t, e)
			var parent *common.ID
			if c.parent != "" {
				parent = testkit.Ptr(ids[c.parent])
			}
			err := e.FolderUC.Move(context.Background(), ids[c.folder], parent, c.index)
			require.ErrorIs(t, err, c.err)
			if c.err == nil {
				assert.Equal(t, c.want, names(t, e, pass, parent))
			}
		})
	}
}

func TestMoveConflicts(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	pass, ids := tree(t, e)
	_, err := e.FolderUC.Create(ctx, pass, testkit.Ptr(ids["Личное"]), "DMS")
	require.NoError(t, err)

	err = e.FolderUC.Move(ctx, ids["DMS"], testkit.Ptr(ids["Личное"]), 0)
	assert.ErrorIs(t, err, errs.NameTaken, "у нового родителя уже есть DMS")

	own, err := e.BlockUC.Create(ctx, blockModel.Edit{Name: "Свой", Icon: "key", Color: 1})
	require.NoError(t, err)
	other, err := e.FolderUC.Create(ctx, own.ID, nil, "Чужая")
	require.NoError(t, err)
	err = e.FolderUC.Move(ctx, ids["DMS"], &other.ID, 0)
	assert.ErrorIs(t, err, errs.FolderTarget, "в папку другого блока — нельзя")
}

// TestDeleteNested — вложенная папка: подпапки и записи — в родителя, ничего не теряется.
func TestDeleteNested(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	pass, ids := tree(t, e)
	access := e.TypeID(t, pass, "Доступ")
	// в Работе уже есть запись — перенесённые встанут после неё
	old := e.Item(t, pass, testkit.Ptr(ids["Работа"]), access, "VPN", "")
	moved := e.Item(t, pass, testkit.Ptr(ids["Mechta"]), access, "Админка", "")
	// подпапка с тем же именем, что у соседа в Работе, и с именем самой удаляемой папки
	_, err := e.FolderUC.Create(ctx, pass, testkit.Ptr(ids["Mechta"]), "DMS")
	require.NoError(t, err)
	_, err = e.FolderUC.Create(ctx, pass, testkit.Ptr(ids["Mechta"]), "Mechta")
	require.NoError(t, err)

	require.NoError(t, e.FolderUC.Delete(ctx, ids["Mechta"], folderModel.DeleteAll, nil), "у вложенной mode не важен")

	assert.Equal(t, []string{"DMS", "link-pay", "DMS (2)", "Mechta"}, names(t, e, pass, testkit.Ptr(ids["Работа"])),
		"подпапки — в конец, совпало имя — «(2)», имя удалённой папки свободно")
	row := e.ItemOf(t, moved)
	assert.Equal(t, ids["Работа"], *row.FolderID)
	assert.Greater(t, row.Sort, e.ItemOf(t, old).Sort, "перенесённая запись — в конце")
	assert.Zero(t, e.Count(t, "SELECT count(*) FROM folder WHERE id = ?", common.Bytes(ids["Mechta"])))
	assert.Empty(t, backups(t, e), "без удаления записей автокопия не нужна")
}

func TestDeleteTop(t *testing.T) {
	cases := []struct {
		name   string
		folder string
		mode   string
		target string
		err    error
	}{
		{"пустая", "Личное", folderModel.DeleteAll, "", nil},
		{"пустая, mode любой", "Личное", "", "", nil},
		{"перенести в другую верхнюю", "Работа", folderModel.DeleteMove, "Личное", nil},
		{"перенести в себя", "Работа", folderModel.DeleteMove, "Работа", errs.FolderTarget},
		{"перенести во вложенную", "Работа", folderModel.DeleteMove, "Mechta", errs.FolderTarget},
		{"перенести без цели", "Работа", folderModel.DeleteMove, "", errs.FolderTarget},
		{"непонятный mode", "Работа", "up", "", errs.FolderTarget},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := testkit.New(t)
			ctx := context.Background()
			pass, ids := tree(t, e)
			item := e.Item(t, pass, testkit.Ptr(ids["Mechta"]), e.TypeID(t, pass, "Доступ"), "Админка", "")
			var target *common.ID
			if c.target != "" {
				target = testkit.Ptr(ids[c.target])
			}
			before := e.Count(t, "SELECT count(*) FROM folder")

			err := e.FolderUC.Delete(ctx, ids[c.folder], c.mode, target)
			require.ErrorIs(t, err, c.err)
			if c.err != nil {
				assert.Equal(t, before, e.Count(t, "SELECT count(*) FROM folder"), "ничего не удалено")
				return
			}
			assert.Equal(t, before-1, e.Count(t, "SELECT count(*) FROM folder"), "удалена только сама папка")
			assert.Equal(t, 1, e.Count(t, "SELECT count(*) FROM item WHERE id = ?", common.Bytes(item)), "запись цела")
			if c.mode == folderModel.DeleteMove {
				assert.Equal(t, []string{"Mechta", "DMS"}, names(t, e, pass, target))
			}
		})
	}
}

// TestDeleteAll — верхняя папка со всем: автокопия, затем папки, записи, поля и строки поиска удалены.
func TestDeleteAll(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	pass, ids := tree(t, e)
	access := e.TypeID(t, pass, "Доступ")
	e.Item(t, pass, testkit.Ptr(ids["link-pay"]), access, "Боевой", "")
	e.Item(t, pass, testkit.Ptr(ids["Работа"]), access, "VPN", "")
	keep := e.Item(t, pass, testkit.Ptr(ids["Личное"]), access, "Почта", "")

	items, folders, err := e.FolderUC.Content(ctx, ids["Работа"])
	require.NoError(t, err)
	assert.Equal(t, 2, items)
	assert.Equal(t, 3, folders)

	require.NoError(t, e.FolderUC.Delete(ctx, ids["Работа"], folderModel.DeleteAll, nil))

	assert.Equal(t, []string{"Личное"}, names(t, e, pass, nil))
	assert.Equal(t, 1, e.Count(t, "SELECT count(*) FROM folder"))
	assert.Equal(t, 1, e.Count(t, "SELECT count(*) FROM item"))
	assert.Equal(t, 1, e.Count(t, "SELECT count(*) FROM item WHERE id = ?", common.Bytes(keep)))
	assert.Equal(t, 1, e.Count(t, "SELECT count(*) FROM field"), "поля удалённых записей — каскадом")
	assert.Equal(t, 1, e.Count(t, `SELECT count(*) FROM item_fts WHERE item_fts MATCH '"почт"'`), "поиск оставшейся записи жив")
	assert.Zero(t, e.Count(t, `SELECT count(*) FROM item_fts WHERE item_fts MATCH '"боев"'`), "строка поиска удалённой записи убрана")
	assert.Len(t, backups(t, e), 1, "перед удалением — автокопия")
}

// TestDeleteAllBackupFails — автокопия не получилась: ничего не удаляем.
func TestDeleteAllBackupFails(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()
	pass, ids := tree(t, e)
	e.Item(t, pass, testkit.Ptr(ids["Работа"]), e.TypeID(t, pass, "Доступ"), "VPN", "")
	uc := folderUsecase.New(e.Tx, e.Folders, failingBackup{}, nil)

	err := uc.Delete(ctx, ids["Работа"], folderModel.DeleteAll, nil)
	require.ErrorIs(t, err, errBackup)
	assert.Equal(t, 5, e.Count(t, "SELECT count(*) FROM folder"))
	assert.Equal(t, 1, e.Count(t, "SELECT count(*) FROM item"))
}

var errBackup = errors.New("disk full")

// failingBackup — подменяет vault.Backup: копия не получилась.
type failingBackup struct{}

func (failingBackup) Backup(context.Context) (string, error) { return "", errBackup }

func backups(t *testing.T, e *testkit.Env) []string {
	t.Helper()
	dirs, err := os.ReadDir(e.BackupDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	require.NoError(t, err)
	var out []string
	for _, d := range dirs {
		files, err := os.ReadDir(e.BackupDir + "/" + d.Name())
		require.NoError(t, err)
		for _, f := range files {
			out = append(out, f.Name())
		}
	}
	return out
}
