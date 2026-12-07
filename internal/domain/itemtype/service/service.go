// Package service — правила типов записей (§23 тема 3, макет modalTypeEdit / fallbackType).
package service

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
	"brassbox/internal/errs"
)

// Service — типы записей.
type Service struct {
	repo repoI
}

// New — сервис типов.
func New(repo repoI) *Service {
	return &Service{repo: repo}
}

// List — типы блока.
func (s *Service) List(ctx context.Context, blockID common.ID) ([]typeModel.Type, error) {
	return s.repo.List(ctx, blockID)
}

// Get — тип по id.
func (s *Service) Get(ctx context.Context, id common.ID) (typeModel.Type, error) {
	return s.repo.Get(ctx, id)
}

// Create — свой тип в блоке. blockKind — какие виды разрешены в блоке (fields / doc / mixed).
func (s *Service) Create(ctx context.Context, blockID common.ID, blockKind string, e typeModel.Edit) (typeModel.Type, error) {
	return s.create(ctx, blockID, blockKind, e, false)
}

// CreateBuiltin — встроенный тип (новый блок и начальные данные базы).
func (s *Service) CreateBuiltin(ctx context.Context, blockID common.ID, blockKind string, e typeModel.Edit) (typeModel.Type, error) {
	return s.create(ctx, blockID, blockKind, e, true)
}

func (s *Service) create(ctx context.Context, blockID common.ID, blockKind string, e typeModel.Edit, builtin bool) (typeModel.Type, error) {
	t := typeModel.Type{ID: common.NewID(), BlockID: blockID, IsSystem: builtin}
	if err := apply(&t, blockKind, e); err != nil {
		return typeModel.Type{}, err
	}
	last, err := s.repo.MaxSort(ctx, blockID)
	if err != nil {
		return typeModel.Type{}, err
	}
	t.Sort = last + 1
	if err := s.repo.Create(ctx, t); err != nil {
		return typeModel.Type{}, err
	}
	return t, nil
}

// Update — правка типа. Вид меняется только у своего типа без записей.
// Старые записи не меняются (поля копируются в запись один раз, §23 тема 3).
func (s *Service) Update(ctx context.Context, id common.ID, blockKind string, e typeModel.Edit) (typeModel.Type, error) {
	old, err := s.repo.Get(ctx, id)
	if err != nil {
		return typeModel.Type{}, err
	}
	if e.Kind != old.Kind {
		if old.IsSystem {
			return typeModel.Type{}, errs.TypeBuiltin
		}
		n, err := s.repo.CountItems(ctx, id)
		if err != nil {
			return typeModel.Type{}, err
		}
		if n > 0 {
			return typeModel.Type{}, errs.TypeKindLocked
		}
	}
	t := old
	if err := apply(&t, blockKind, e); err != nil {
		return typeModel.Type{}, err
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return typeModel.Type{}, err
	}
	// включили статус — записям без статуса «Открыто»; выключили — статус остаётся, но не показывается
	if t.HasStatus && !old.HasStatus {
		if err := s.repo.OpenItemsStatus(ctx, id); err != nil {
			return typeModel.Type{}, err
		}
	}
	return t, nil
}

// Delete — удалить свой тип; его записи переходят во встроенный тип того же вида
// (нет такого — в любой встроенный тип блока), данные записей целы.
func (s *Service) Delete(ctx context.Context, id common.ID) error {
	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if t.IsSystem {
		return errs.TypeBuiltin
	}
	list, err := s.repo.List(ctx, t.BlockID)
	if err != nil {
		return err
	}
	to, ok := fallback(list, t.Kind)
	if !ok {
		return errs.Internal // в каждом блоке есть встроенный тип (начальные данные / создание блока)
	}
	if err := s.repo.ReassignItems(ctx, id, to.ID, to.HasStatus); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

// fallback — встроенный тип того же вида, иначе любой встроенный (fallbackType, app.html:2279).
func fallback(list []typeModel.Type, kind string) (typeModel.Type, bool) {
	var anyBuiltin *typeModel.Type
	for i, t := range list {
		if !t.IsSystem {
			continue
		}
		if t.Kind == kind {
			return t, true
		}
		if anyBuiltin == nil {
			anyBuiltin = &list[i]
		}
	}
	if anyBuiltin != nil {
		return *anyBuiltin, true
	}
	return typeModel.Type{}, false
}

// apply — проверить ввод и перенести в тип.
func apply(t *typeModel.Type, blockKind string, e typeModel.Edit) error {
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
	if e.Kind != common.KindFields && e.Kind != common.KindDoc {
		return errs.KindNotAllowed
	}
	if blockKind != common.KindMixed && blockKind != e.Kind {
		return errs.KindNotAllowed
	}
	envs, err := cleanEnvs(e.Envs)
	if err != nil {
		return err
	}
	fields, err := cleanFields(e.Fields)
	if err != nil {
		return err
	}
	switch e.Kind {
	case common.KindFields:
		if strings.TrimSpace(e.Template) != "" || e.HasStatus {
			return errs.TypeFieldsDoc
		}
	case common.KindDoc:
		if len(envs) > 0 || len(fields) > 0 {
			return errs.TypeFieldsDoc
		}
		if len(e.Template) > common.MaxTemplate {
			return errs.TemplateTooBig
		}
	}
	t.Name, t.Icon, t.Color, t.Kind = name, e.Icon, e.Color, e.Kind
	t.Template, t.HasStatus, t.Envs, t.Fields = "", false, envs, fields
	if e.Kind == common.KindDoc {
		t.Template, t.HasStatus = e.Template, e.HasStatus
	}
	return nil
}

// cleanEnvs — без пустых; повтор (без учёта регистра и ё) — ошибка.
func cleanEnvs(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, env := range in {
		env = strings.TrimSpace(env)
		if env == "" {
			continue
		}
		if utf8.RuneCountInString(env) > common.MaxName {
			return nil, errs.NameTooLong
		}
		key := common.Norm(env)
		if seen[key] {
			return nil, errs.EnvDuplicate
		}
		seen[key] = true
		out = append(out, env)
	}
	return out, nil
}

// cleanFields — поле без названия отбрасывается; вид — из списка.
func cleanFields(in []typeModel.Field) ([]typeModel.Field, error) {
	out := make([]typeModel.Field, 0, len(in))
	for _, f := range in {
		label := strings.TrimSpace(f.Label)
		if label == "" {
			continue
		}
		if utf8.RuneCountInString(label) > common.MaxName {
			return nil, errs.NameTooLong
		}
		if !slices.Contains(typeModel.FieldKinds, f.Kind) {
			return nil, errs.FieldKind
		}
		out = append(out, typeModel.Field{Label: label, Kind: f.Kind})
	}
	return out, nil
}
