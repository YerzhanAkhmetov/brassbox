// Package model — папка: дерево внутри одного блока.
package model

import "brassbox/internal/domain/common"

// Folder — папка.
type Folder struct {
	ID       common.ID
	BlockID  common.ID
	ParentID *common.ID // nil — верхний уровень
	Name     string
	Sort     int // порядок среди соседей
}

// Как удалить папку с содержимым (макет modalDeleteFolder, app.html:2316).
const (
	DeleteUp   = "up"   // вложенная: содержимое — в родительскую папку
	DeleteMove = "move" // верхняя: содержимое — в другую верхнюю папку
	DeleteAll  = "all"  // верхняя: удалить вместе с папками и записями (перед этим — автокопия)
)
