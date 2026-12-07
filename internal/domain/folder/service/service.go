// Package service — правила папок: дерево в одном блоке, без циклов, имена у соседей не повторяются,
// удаление — как в макете (modalDeleteFolder, app.html:2316).
package service

import (
	"context"

	"brassbox/internal/domain/common"
	folderModel "brassbox/internal/domain/folder/model"
	"brassbox/internal/errs"
)

// Service — папки.
type Service struct {
	repo repoI
}

// New — сервис папок.
func New(repo repoI) *Service {
	return &Service{repo: repo}
}

// List — все папки блока по sort (дерево — по ParentID).
func (s *Service) List(ctx context.Context, blockID common.ID) ([]folderModel.Folder, error) {
	return s.repo.List(ctx, blockID)
}

// Get — папка по id.
func (s *Service) Get(ctx context.Context, id common.ID) (folderModel.Folder, error) {
	return s.repo.Get(ctx, id)
}

// Create — новая папка в конце родителя (nil — верхний уровень).
func (s *Service) Create(ctx context.Context, blockID common.ID, parentID *common.ID, name string) (folderModel.Folder, error) {
	name, err := common.CleanName(name)
	if err != nil {
		return folderModel.Folder{}, err
	}
	all, err := s.repo.List(ctx, blockID)
	if err != nil {
		return folderModel.Folder{}, err
	}
	if parentID != nil && !contains(all, *parentID) {
		return folderModel.Folder{}, errs.FolderTarget // нет такой папки или она в другом блоке
	}
	f := folderModel.Folder{ID: common.NewID(), BlockID: blockID, ParentID: parentID, Name: name}
	if err := s.checkName(ctx, f); err != nil {
		return folderModel.Folder{}, err
	}
	f.Sort = lastSort(all, parentID) + 1
	if err := s.repo.Create(ctx, f); err != nil {
		return folderModel.Folder{}, err
	}
	return f, nil
}

// Rename — новое имя (у соседей не повторяется).
func (s *Service) Rename(ctx context.Context, id common.ID, name string) (folderModel.Folder, error) {
	f, err := s.repo.Get(ctx, id)
	if err != nil {
		return folderModel.Folder{}, err
	}
	if f.Name, err = common.CleanName(name); err != nil {
		return folderModel.Folder{}, err
	}
	if err := s.checkName(ctx, f); err != nil {
		return folderModel.Folder{}, err
	}
	if err := s.repo.Rename(ctx, id, f.Name); err != nil {
		return folderModel.Folder{}, err
	}
	return f, nil
}

// Move — перенести в parentID (nil — верхний уровень) на позицию index среди его папок.
// Нельзя в себя, во вложенную и в другой блок; имя у новых соседей не должно повторяться.
func (s *Service) Move(ctx context.Context, id common.ID, parentID *common.ID, index int) error {
	f, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	all, err := s.repo.List(ctx, f.BlockID)
	if err != nil {
		return err
	}
	if parentID != nil {
		if !contains(all, *parentID) {
			return errs.FolderTarget
		}
		if descendants(all, id)[*parentID] {
			return errs.FolderCycle
		}
	}
	if !common.SameID(parentID, f.ParentID) {
		f.ParentID = parentID
		if err := s.checkName(ctx, f); err != nil {
			return err
		}
	}
	order := common.Place(children(all, parentID, id), id, index)
	for i, fid := range order {
		if err := s.repo.Place(ctx, fid, parentID, i+1); err != nil {
			return err
		}
	}
	return nil
}

// Content — сколько записей и подпапок внутри (на всю глубину).
func (s *Service) Content(ctx context.Context, id common.ID) (items, folders int, err error) {
	f, err := s.repo.Get(ctx, id)
	if err != nil {
		return 0, 0, err
	}
	all, err := s.repo.List(ctx, f.BlockID)
	if err != nil {
		return 0, 0, err
	}
	for fid := range descendants(all, id) {
		n, err := s.repo.CountItems(ctx, fid)
		if err != nil {
			return 0, 0, err
		}
		items += n
		if fid != id {
			folders++
		}
	}
	return items, folders, nil
}

// Delete — удалить папку.
//   - вложенная: подпапки и записи переходят в родителя (mode не важен);
//   - верхняя пустая: просто удаляется;
//   - верхняя, DeleteMove: содержимое — в верхнюю папку target;
//   - верхняя, DeleteAll: удалить всё внутри (автокопию перед этим делает usecase).
//
// Подпапки встают в конец нового родителя; совпало имя — «Имя (2)».
func (s *Service) Delete(ctx context.Context, id common.ID, mode string, target *common.ID) error {
	f, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	all, err := s.repo.List(ctx, f.BlockID)
	if err != nil {
		return err
	}
	if f.ParentID != nil {
		return s.moveContent(ctx, all, f, f.ParentID)
	}
	items, folders, err := s.Content(ctx, id)
	if err != nil {
		return err
	}
	if items == 0 && folders == 0 {
		return s.repo.Delete(ctx, id)
	}
	switch mode {
	case folderModel.DeleteMove:
		if target == nil || *target == id || !isTop(all, *target) {
			return errs.FolderTarget
		}
		return s.moveContent(ctx, all, f, target)
	case folderModel.DeleteAll:
		return s.deleteTree(ctx, all, id)
	default:
		return errs.FolderTarget
	}
}

// moveContent — подпапки и записи f → dest, затем удалить f.
func (s *Service) moveContent(ctx context.Context, all []folderModel.Folder, f folderModel.Folder, dest *common.ID) error {
	// f уходит: освобождаем её имя, чтобы подпапка с тем же именем не стала «Имя (2)» (всё в одной tx)
	if err := s.repo.Rename(ctx, f.ID, "\x00"+f.ID.String()); err != nil {
		return err
	}
	sort := lastSort(all, dest)
	for _, c := range all {
		if c.ParentID == nil || *c.ParentID != f.ID {
			continue
		}
		name, err := s.freeName(ctx, f.BlockID, dest, c.Name, c.ID)
		if err != nil {
			return err
		}
		if name != c.Name {
			if err := s.repo.Rename(ctx, c.ID, name); err != nil {
				return err
			}
		}
		sort++
		if err := s.repo.Place(ctx, c.ID, dest, sort); err != nil {
			return err
		}
	}
	shift, err := s.repo.MaxItemSort(ctx, f.BlockID, dest)
	if err != nil {
		return err
	}
	if err := s.repo.MoveItems(ctx, f.ID, dest, shift); err != nil {
		return err
	}
	return s.repo.Delete(ctx, f.ID)
}

// deleteTree — записи и папки поддерева, от самых глубоких к корню.
func (s *Service) deleteTree(ctx context.Context, all []folderModel.Folder, id common.ID) error {
	for _, c := range all {
		if c.ParentID != nil && *c.ParentID == id {
			if err := s.deleteTree(ctx, all, c.ID); err != nil {
				return err
			}
		}
	}
	if err := s.repo.DeleteItems(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

// checkName — у соседей нет такого же имени (без учёта регистра и ё).
func (s *Service) checkName(ctx context.Context, f folderModel.Folder) error {
	taken, err := s.repo.NameTaken(ctx, f.BlockID, f.ParentID, common.Norm(f.Name), f.ID)
	if err != nil {
		return err
	}
	if taken {
		return errs.NameTaken
	}
	return nil
}

// freeName — name, а если занят у родителя — «name (2)», «name (3)»…
func (s *Service) freeName(ctx context.Context, blockID common.ID, parentID *common.ID, name string, self common.ID) (string, error) {
	for i := 1; i <= common.NameAttempts; i++ {
		candidate := common.NumberedName(name, i)
		taken, err := s.repo.NameTaken(ctx, blockID, parentID, common.Norm(candidate), self)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}
	return "", errs.NameTaken
}

// --- дерево ---

func contains(all []folderModel.Folder, id common.ID) bool {
	for _, f := range all {
		if f.ID == id {
			return true
		}
	}
	return false
}

func isTop(all []folderModel.Folder, id common.ID) bool {
	for _, f := range all {
		if f.ID == id {
			return f.ParentID == nil
		}
	}
	return false
}

// descendants — id и все вложенные в него папки.
func descendants(all []folderModel.Folder, id common.ID) map[common.ID]bool {
	set := map[common.ID]bool{id: true}
	for changed := true; changed; {
		changed = false
		for _, f := range all {
			if f.ParentID != nil && set[*f.ParentID] && !set[f.ID] {
				set[f.ID] = true
				changed = true
			}
		}
	}
	return set
}

// children — id папок родителя по порядку, кроме except.
func children(all []folderModel.Folder, parentID *common.ID, except common.ID) []common.ID {
	var out []common.ID
	for _, f := range all { // all уже по sort
		if f.ID != except && common.SameID(f.ParentID, parentID) {
			out = append(out, f.ID)
		}
	}
	return out
}

func lastSort(all []folderModel.Folder, parentID *common.ID) int {
	last := 0
	for _, f := range all {
		if common.SameID(f.ParentID, parentID) {
			last = max(last, f.Sort)
		}
	}
	return last
}
