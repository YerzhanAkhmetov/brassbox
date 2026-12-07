// Package service — правила блоков (§23): системный не трогаем, удаляем только пустой, имена не повторяются.
package service

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	blockModel "brassbox/internal/domain/block/model"
	"brassbox/internal/domain/common"
	"brassbox/internal/errs"
)

// Service — блоки.
type Service struct {
	repo repoI
	now  func() time.Time
}

// New — сервис блоков. now — часы (nil — time.Now).
func New(repo repoI, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{repo: repo, now: now}
}

// List — все блоки по порядку.
func (s *Service) List(ctx context.Context) ([]blockModel.Block, error) {
	return s.repo.List(ctx)
}

// Get — блок по id.
func (s *Service) Get(ctx context.Context, id common.ID) (blockModel.Block, error) {
	return s.repo.Get(ctx, id)
}

// Create — свой блок (вид mixed) в конце списка. Встроенные типы добавляет usecase.
func (s *Service) Create(ctx context.Context, e blockModel.Edit) (blockModel.Block, error) {
	return s.create(ctx, e, common.KindMixed, false)
}

// CreateSystem — системный блок (только для начальных данных новой базы).
func (s *Service) CreateSystem(ctx context.Context, e blockModel.Edit, kind string) (blockModel.Block, error) {
	return s.create(ctx, e, kind, true)
}

func (s *Service) create(ctx context.Context, e blockModel.Edit, kind string, system bool) (blockModel.Block, error) {
	b := blockModel.Block{ID: common.NewID(), Kind: kind, IsSystem: system, CreatedAt: s.now()}
	if err := s.apply(ctx, &b, e); err != nil {
		return blockModel.Block{}, err
	}
	last, err := s.repo.MaxSort(ctx)
	if err != nil {
		return blockModel.Block{}, err
	}
	b.Sort = last + 1
	if err := s.repo.Create(ctx, b); err != nil {
		return blockModel.Block{}, err
	}
	return b, nil
}

// Update — имя, значок, цвет, настройки. У системного меняются только значок, цвет и настройки.
func (s *Service) Update(ctx context.Context, id common.ID, e blockModel.Edit) (blockModel.Block, error) {
	b, err := s.repo.Get(ctx, id)
	if err != nil {
		return blockModel.Block{}, err
	}
	if b.IsSystem && strings.TrimSpace(e.Name) != b.Name {
		return blockModel.Block{}, errs.BlockSystem
	}
	if err := s.apply(ctx, &b, e); err != nil {
		return blockModel.Block{}, err
	}
	if err := s.repo.Update(ctx, b); err != nil {
		return blockModel.Block{}, err
	}
	return b, nil
}

// apply — проверить ввод и перенести в блок.
func (s *Service) apply(ctx context.Context, b *blockModel.Block, e blockModel.Edit) error {
	name, err := common.CleanName(e.Name)
	if err != nil {
		return err
	}
	if err := common.CheckIcon(e.Icon); err != nil {
		return err
	}
	if err := common.CheckColor(e.Color); err != nil {
		return err
	}
	settings, err := cleanSettings(e.Settings)
	if err != nil {
		return err
	}
	taken, err := s.repo.NameTaken(ctx, common.Norm(name), b.ID)
	if err != nil {
		return err
	}
	if taken {
		return errs.NameTaken
	}
	b.Name, b.Icon, b.Color, b.Settings = name, e.Icon, e.Color, settings
	return nil
}

// Reorder — новый порядок блоков: ids — все блоки, каждый один раз.
func (s *Service) Reorder(ctx context.Context, ids []common.ID) error {
	list, err := s.repo.List(ctx)
	if err != nil {
		return err
	}
	have := make([]common.ID, 0, len(list))
	for _, b := range list {
		have = append(have, b.ID)
	}
	if !common.SameSet(have, ids) {
		return errs.OrderMismatch
	}
	for i, id := range ids {
		if err := s.repo.SetSort(ctx, id, i+1); err != nil {
			return err
		}
	}
	return nil
}

// Delete — удалить свой пустой блок (без папок и записей); его типы удаляются вместе с ним.
func (s *Service) Delete(ctx context.Context, id common.ID) error {
	b, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if b.IsSystem {
		return errs.BlockSystem
	}
	items, folders, err := s.repo.Content(ctx, id)
	if err != nil {
		return err
	}
	if items > 0 || folders > 0 {
		return errs.BlockNotEmpty
	}
	return s.repo.Delete(ctx, id)
}

// cleanSettings — JSON-объект не больше MaxSettings; пусто — "{}".
func cleanSettings(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "{}", nil
	}
	if len(raw) > common.MaxSettings {
		return "", errs.SettingsInvalid
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil || obj == nil {
		return "", errs.SettingsInvalid
	}
	return raw, nil
}
