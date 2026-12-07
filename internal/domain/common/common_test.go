package common

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"brassbox/internal/errs"
)

func TestNorm(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Пароль", "пароль"},
		{"  Ёлки  ", "елки"},
		{"ЁЖИК", "ежик"},
		{"MiXeD Ёё", "mixed ее"},
		{"", ""},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, Norm(c.in), c.in)
	}
}

func TestCleanName(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
		err  error
	}{
		{"обычное", "Работа", "Работа", nil},
		{"пробелы по краям", "  Работа \t", "Работа", nil},
		{"пусто", "", "", errs.NameEmpty},
		{"только пробелы", "   ", "", errs.NameEmpty},
		{"ровно 200 символов (кириллица)", strings.Repeat("я", 200), strings.Repeat("я", 200), nil},
		{"201 символ", strings.Repeat("я", 201), "", errs.NameTooLong},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := CleanName(c.in)
			assert.ErrorIs(t, err, c.err)
			assert.Equal(t, c.want, got)
		})
	}
}

func TestCheckIconColor(t *testing.T) {
	assert.NoError(t, CheckIcon("key"))
	assert.ErrorIs(t, CheckIcon("KEY"), errs.IconInvalid)
	assert.ErrorIs(t, CheckIcon("<svg>"), errs.IconInvalid)
	assert.NoError(t, CheckColor(1))
	assert.NoError(t, CheckColor(8))
	assert.ErrorIs(t, CheckColor(0), errs.ColorInvalid)
	assert.ErrorIs(t, CheckColor(9), errs.ColorInvalid)
}

func TestPlace(t *testing.T) {
	a, b, c := NewID(), NewID(), NewID()
	assert.Equal(t, []ID{c, a, b}, Place([]ID{a, b, c}, c, 0))
	assert.Equal(t, []ID{b, a, c}, Place([]ID{a, b, c}, a, 1))
	assert.Equal(t, []ID{b, c, a}, Place([]ID{a, b, c}, a, 99), "за краем — в конец")
	assert.Equal(t, []ID{a, b, c}, Place([]ID{b, c}, a, -5), "отрицательный — в начало, нового — вставить")
}

func TestSameSet(t *testing.T) {
	a, b, c := NewID(), NewID(), NewID()
	assert.True(t, SameSet([]ID{a, b}, []ID{b, a}))
	assert.False(t, SameSet([]ID{a, b}, []ID{a, c}))
	assert.False(t, SameSet([]ID{a, b}, []ID{a}))
	assert.False(t, SameSet([]ID{a, a}, []ID{a, b}), "повтор")
	assert.False(t, SameSet([]ID{a, b}, []ID{a, a}), "повтор во втором")
}

func TestNumberedNameAndIDs(t *testing.T) {
	assert.Equal(t, "Имя", NumberedName("Имя", 1))
	assert.Equal(t, "Имя (2)", NumberedName("Имя", 2))

	id := NewID()
	back, err := FromBytes(Bytes(id))
	assert.NoError(t, err)
	assert.Equal(t, id, back)
	assert.Equal(t, byte(7), id[6]>>4, "UUID версии 7")

	opt, err := OptFromBytes(nil)
	assert.NoError(t, err)
	assert.Nil(t, opt)
	assert.Nil(t, OptBytes(nil))
	assert.True(t, SameID(nil, nil))
	assert.False(t, SameID(&id, nil))
}
