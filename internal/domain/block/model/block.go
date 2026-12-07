// Package model — блок: отдельная зона со своими папками, типами и записями.
package model

import (
	"time"

	"brassbox/internal/domain/common"
)

// Block — блок (Пароли, Документация, свои).
type Block struct {
	ID        common.ID
	Name      string
	Icon      string
	Color     int
	Kind      string // common.KindFields / KindDoc / KindMixed — какие типы записей можно
	Sort      int
	IsSystem  bool   // системный: не переименовать, не удалить
	Settings  string // JSON настроек вида (решает фронт), по умолчанию "{}"
	CreatedAt time.Time
	ItemCount int // только в List
}

// Edit — что меняет пользователь.
type Edit struct {
	Name     string
	Icon     string
	Color    int
	Settings string // пусто — "{}"
}

// Allows — можно ли в блоке тип такого вида.
func (b Block) Allows(kind string) bool {
	return b.Kind == common.KindMixed || b.Kind == kind
}
