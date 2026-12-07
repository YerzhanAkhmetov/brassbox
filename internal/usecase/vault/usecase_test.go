package vault_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
	"brassbox/internal/domain/itemtype/preset"
	"brassbox/internal/testkit"
	vaultUsecase "brassbox/internal/usecase/vault"
)

// TestCreateSeed — новая база: два системных блока и их типы (решение 3 раунда 1).
func TestCreateSeed(t *testing.T) {
	e := testkit.New(t)
	ctx := context.Background()

	blocks, err := e.BlockUC.List(ctx)
	require.NoError(t, err)
	require.Len(t, blocks, 2)
	assert.Equal(t, "Пароли", blocks[0].Name)
	assert.Equal(t, common.KindFields, blocks[0].Kind)
	assert.Equal(t, "Документация", blocks[1].Name)
	assert.Equal(t, common.KindDoc, blocks[1].Kind)
	for _, b := range blocks {
		assert.True(t, b.IsSystem, b.Name)
		assert.Equal(t, "{}", b.Settings)
	}

	pass, err := e.TypeUC.List(ctx, blocks[0].ID)
	require.NoError(t, err)
	require.Len(t, pass, 2)
	assert.Equal(t, "Доступ", pass[0].Name)
	assert.True(t, pass[0].IsSystem)
	assert.Empty(t, pass[0].Envs)
	assert.Equal(t, []typeModel.Field{{Label: "Логин", Kind: "text"}, {Label: "Пароль", Kind: "password"}, {Label: "Ссылка", Kind: "url"}}, pass[0].Fields)
	assert.Equal(t, "Сервис (.env)", pass[1].Name)
	assert.Equal(t, []string{"Тест", "Прод"}, pass[1].Envs)
	assert.Empty(t, pass[1].Fields)

	docs, err := e.TypeUC.List(ctx, blocks[1].ID)
	require.NoError(t, err)
	require.Len(t, docs, 3)
	assert.Equal(t, "Документ", docs[0].Name)
	assert.True(t, docs[0].IsSystem)
	assert.Equal(t, "Проблема", docs[1].Name)
	assert.False(t, docs[1].IsSystem, "готовый, но не встроенный — можно удалить")
	assert.True(t, docs[1].HasStatus)
	assert.Equal(t, preset.ProblemTemplate, docs[1].Template)
	assert.Equal(t, "Решение", docs[2].Name)
	assert.Equal(t, preset.FixTemplate, docs[2].Template)
	assert.False(t, docs[2].HasStatus)
}

// TestCreateSeedFails — начальные данные не записались: база закрыта, файл удалён.
func TestCreateSeedFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.pwv")
	v := &fakeVault{path: path}
	uc := vaultUsecase.New(v, runTx{}, failingBlocks{}, nil)

	err := uc.Create(context.Background(), path, nil, "")
	require.ErrorIs(t, err, errSeed)
	assert.True(t, v.closed)
	_, statErr := os.Stat(path)
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "файл новой базы удалён")
}

var errSeed = errors.New("seed failed")

// fakeVault — подменяет service/vault: Create пишет пустой файл.
type fakeVault struct {
	path   string
	closed bool
}

func (f *fakeVault) Create(context.Context, string, []byte, string) error {
	return os.WriteFile(f.path, []byte("x"), 0o600)
}

func (f *fakeVault) Close() error { f.closed = true; return nil }

// runTx — подменяет storage.TxManager: просто вызывает fn.
type runTx struct{}

func (runTx) Do(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

// failingBlocks — подменяет сервис блоков: создание падает.
type failingBlocks struct{}

func (failingBlocks) CreateSystem(context.Context, blockModel.Edit, string) (blockModel.Block, error) {
	return blockModel.Block{}, errSeed
}
