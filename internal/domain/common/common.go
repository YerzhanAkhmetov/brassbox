// Package common — общее для доменных модулей: id, нормализация текста, проверки ввода, порядок.
package common

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"brassbox/internal/errs"
)

// ID — UUID v7 (в базе — BLOB 16 байт): уникален между базами, растёт со временем создания.
type ID = uuid.UUID

// Виды записей и блоков.
const (
	KindFields = "fields" // поля (Доступ, Сервис)
	KindDoc    = "doc"    // страница (Документ)
	KindMixed  = "mixed"  // блок, где можно и то и другое (свой блок)
)

// Пределы ввода (решения этапа 3, раунд 2).
const (
	MaxName      = 200     // символов в названии
	MaxSettings  = 4 << 10 // байт JSON настроек блока
	MaxTemplate  = 5 << 20 // байт HTML заготовки / документа
	MaxColor     = 8       // цвета 1…8 (--av-1…--av-8 в pv.css)
	NameAttempts = 100     // сколько вариантов «Имя (N)» пробуем при совпадении
)

// Icons — значки, которые можно выбрать (ICONS_PICK в макете app.html:129).
var Icons = []string{
	"key", "note", "alert", "flow", "wrench", "db", "globe", "git",
	"server", "card", "terminal", "shield", "user", "lock", "image", "layers",
}

// NewID — новый UUID v7.
func NewID() ID {
	return uuid.Must(uuid.NewV7())
}

// Bytes — id для базы.
func Bytes(id ID) []byte {
	return id[:]
}

// OptBytes — необязательный id для базы (nil → NULL).
func OptBytes(id *ID) []byte {
	if id == nil {
		return nil
	}
	return id[:]
}

// FromBytes — id из базы.
func FromBytes(b []byte) (ID, error) {
	return uuid.FromBytes(b)
}

// OptFromBytes — необязательный id из базы (NULL → nil).
func OptFromBytes(b []byte) (*ID, error) {
	if b == nil {
		return nil, nil
	}
	id, err := uuid.FromBytes(b)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// SameID — равны ли необязательные id (оба nil — равны).
func SameID(a, b *ID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// Norm — текст для сравнения и поиска: без пробелов по краям, нижний регистр, ё → е.
// FTS5 и LIKE сами кириллицу так не приводят (прототип, §20.7).
func Norm(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.ReplaceAll(s, "ё", "е")
}

// CleanName — название без пробелов по краям, 1…MaxName символов.
func CleanName(s string) (string, error) {
	s = strings.TrimSpace(s)
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return "", errs.NameEmpty
	case n > MaxName:
		return "", errs.NameTooLong
	}
	return s, nil
}

// NumberedName — «Имя», «Имя (2)», «Имя (3)»…: i ≤ 1 — без номера.
func NumberedName(name string, i int) string {
	if i <= 1 {
		return name
	}
	return name + " (" + strconv.Itoa(i) + ")"
}

// CheckIcon — значок из списка.
func CheckIcon(icon string) error {
	if !slices.Contains(Icons, icon) {
		return errs.IconInvalid
	}
	return nil
}

// CheckColor — цвет 1…MaxColor.
func CheckColor(color int) error {
	if color < 1 || color > MaxColor {
		return errs.ColorInvalid
	}
	return nil
}

// Place — переставить id в списке на позицию index (обрезается до границ).
// Нет id в списке — вставляется. Возвращает новый срез.
func Place(ids []ID, id ID, index int) []ID {
	out := make([]ID, 0, len(ids)+1)
	for _, x := range ids {
		if x != id {
			out = append(out, x)
		}
	}
	index = min(max(index, 0), len(out))
	return slices.Insert(out, index, id)
}

// SameSet — одинаковый набор id без повторов (порядок не важен).
func SameSet(a, b []ID) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[ID]bool, len(a))
	for _, x := range a {
		if seen[x] {
			return false
		}
		seen[x] = true
	}
	for _, x := range b {
		if !seen[x] {
			return false
		}
		delete(seen, x)
	}
	return true
}
