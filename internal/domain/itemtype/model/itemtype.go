// Package model — тип записи: свой у каждого блока, задаёт поля и окружения (или заготовку страницы).
package model

import "brassbox/internal/domain/common"

// Виды полей — закрытый список (§23 тема 3, FIELD_TYPES в app.html:126).
const (
	FieldText     = "text"
	FieldPassword = "password" // секрет: хранится зашифрованным отдельно
	FieldURL      = "url"
	FieldPath     = "path"
	FieldNote     = "note"
	FieldConfig   = "config"
)

// FieldKinds — все виды полей.
var FieldKinds = []string{FieldText, FieldPassword, FieldURL, FieldPath, FieldNote, FieldConfig}

// Type — тип записи.
type Type struct {
	ID        common.ID
	BlockID   common.ID
	Name      string
	Icon      string
	Color     int
	Kind      string // common.KindFields / common.KindDoc
	Template  string // заготовка новой страницы (только doc)
	HasStatus bool   // «Открыто / Решено» (только doc)
	IsSystem  bool   // встроенный: не удалить, вид не меняется
	Sort      int
	Envs      []string // окружения — вкладки новой записи (только fields); пусто — одна вкладка «Общее»
	Fields    []Field  // поля по умолчанию в каждой вкладке (только fields)
}

// Field — поле по умолчанию.
type Field struct {
	Label string
	Kind  string
}

// Edit — что задаёт пользователь в редакторе типа.
type Edit struct {
	Name      string
	Icon      string
	Color     int
	Kind      string
	Template  string
	HasStatus bool
	Envs      []string
	Fields    []Field
}
