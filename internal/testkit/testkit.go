// Package testkit — для тестов: настоящая зашифрованная база во временной папке
// со схемой и начальными данными, собранные сервисы и сценарии. В программу не входит.
package testkit

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	blockRepo "brassbox/internal/domain/block/repo"
	blockService "brassbox/internal/domain/block/service"
	"brassbox/internal/domain/common"
	folderRepo "brassbox/internal/domain/folder/repo"
	folderService "brassbox/internal/domain/folder/service"
	typeRepo "brassbox/internal/domain/itemtype/repo"
	typeService "brassbox/internal/domain/itemtype/service"
	"brassbox/internal/service/crypto"
	headerService "brassbox/internal/service/header/service"
	vaultService "brassbox/internal/service/vault/service"
	"brassbox/internal/storage"
	blockUsecase "brassbox/internal/usecase/block"
	folderUsecase "brassbox/internal/usecase/folder"
	typeUsecase "brassbox/internal/usecase/itemtype"
	vaultUsecase "brassbox/internal/usecase/vault"
)

// fastKDF — Argon2id для тестов (быстро).
var fastKDF = crypto.KDFParams{MemoryKiB: 64, Time: 1, Threads: 1}

// Env — открытая новая база и всё, что над ней.
type Env struct {
	Path      string
	BackupDir string
	Vault     *vaultService.Service
	Tx        *storage.TxManager

	Blocks  *blockService.Service
	Types   *typeService.Service
	Folders *folderService.Service

	VaultUC  *vaultUsecase.Usecase
	BlockUC  *blockUsecase.Usecase
	TypeUC   *typeUsecase.Usecase
	FolderUC *folderUsecase.Usecase
}

// New — новая база (Create usecase: схема + начальные данные).
func New(t *testing.T) *Env {
	t.Helper()
	root := t.TempDir()
	e := &Env{
		Path:      filepath.Join(root, "vaults", "vault.pwv"),
		BackupDir: filepath.Join(root, "backups"),
	}
	require.NoError(t, os.MkdirAll(filepath.Dir(e.Path), 0o700))

	hdr := headerService.New(headerService.WithKDF(fastKDF))
	v, err := vaultService.New(hdr, e.BackupDir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = v.Close() })
	e.Vault = v
	e.Tx = storage.NewTxManager(v.DB)

	e.Blocks = blockService.New(blockRepo.New(e.Tx), nil)
	e.Types = typeService.New(typeRepo.New(e.Tx))
	e.Folders = folderService.New(folderRepo.New(e.Tx))

	e.VaultUC = vaultUsecase.New(v, e.Tx, e.Blocks, e.Types)
	e.BlockUC = blockUsecase.New(e.Tx, e.Blocks, e.Types)
	e.TypeUC = typeUsecase.New(e.Tx, e.Blocks, e.Types)
	e.FolderUC = folderUsecase.New(e.Tx, e.Folders, v, nil)

	require.NoError(t, e.VaultUC.Create(context.Background(), e.Path, crypto.NewKey(), ""))
	return e
}

// DB — открытая база.
func (e *Env) DB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := e.Vault.DB()
	require.NoError(t, err)
	return db
}

// BlockID — id блока по имени.
func (e *Env) BlockID(t *testing.T, name string) common.ID {
	t.Helper()
	list, err := e.BlockUC.List(context.Background())
	require.NoError(t, err)
	for _, b := range list {
		if b.Name == name {
			return b.ID
		}
	}
	t.Fatalf("block %q not found", name)
	return common.ID{}
}

// TypeID — id типа блока по имени.
func (e *Env) TypeID(t *testing.T, blockID common.ID, name string) common.ID {
	t.Helper()
	list, err := e.TypeUC.List(context.Background(), blockID)
	require.NoError(t, err)
	for _, x := range list {
		if x.Name == name {
			return x.ID
		}
	}
	t.Fatalf("type %q not found", name)
	return common.ID{}
}

// Item — запись прямо в базу (сценариев записей ещё нет — этап 3б), со строкой поиска.
// status "" — NULL. Возвращает id.
func (e *Env) Item(t *testing.T, blockID common.ID, folderID *common.ID, typeID common.ID, name, status string) common.ID {
	t.Helper()
	ctx := context.Background()
	db := e.DB(t)
	id := common.NewID()
	var st any
	if status != "" {
		st = status
	}
	res, err := db.ExecContext(ctx, `INSERT INTO item (id, block_id, folder_id, type_id, name, name_norm, status, sort, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, (SELECT coalesce(max(sort), 0) + 1 FROM item), 1, 1)`,
		common.Bytes(id), common.Bytes(blockID), common.OptBytes(folderID), common.Bytes(typeID), name, common.Norm(name), st)
	require.NoError(t, err)
	seq, err := res.LastInsertId()
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO item_fts (rowid, title, body) VALUES (?, ?, '')`, seq, common.Norm(name))
	require.NoError(t, err)
	sid := common.NewID()
	_, err = db.ExecContext(ctx, `INSERT INTO section (id, item_id, name, sort) VALUES (?, ?, 'Общее', 1)`, common.Bytes(sid), common.Bytes(id))
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO field (id, section_id, label, kind, value, sort) VALUES (?, ?, 'Логин', 'text', 'user', 1)`,
		common.Bytes(common.NewID()), common.Bytes(sid))
	require.NoError(t, err)
	return id
}

// Count — SELECT count(*) … с параметрами.
func (e *Env) Count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, e.DB(t).QueryRowContext(context.Background(), query, args...).Scan(&n))
	return n
}

// ItemRow — папка, тип, статус и sort записи.
type ItemRow struct {
	FolderID *common.ID
	TypeID   common.ID
	Status   sql.NullString
	Sort     int
}

// ItemOf — строка записи.
func (e *Env) ItemOf(t *testing.T, id common.ID) ItemRow {
	t.Helper()
	var folder, typ []byte
	var r ItemRow
	err := e.DB(t).QueryRowContext(context.Background(),
		`SELECT folder_id, type_id, status, sort FROM item WHERE id = ?`, common.Bytes(id)).Scan(&folder, &typ, &r.Status, &r.Sort)
	require.NoError(t, err)
	r.FolderID, err = common.OptFromBytes(folder)
	require.NoError(t, err)
	r.TypeID, err = common.FromBytes(typ)
	require.NoError(t, err)
	return r
}

// Ptr — указатель на id (для необязательных параметров).
func Ptr(id common.ID) *common.ID {
	return &id
}
