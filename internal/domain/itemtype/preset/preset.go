// Package preset — встроенные и готовые типы записей (макет app.html:174–194, заготовки TPL — app.html:132).
package preset

import (
	"brassbox/internal/domain/common"
	typeModel "brassbox/internal/domain/itemtype/model"
)

// Заготовки страниц (TPL.problem / TPL.fix в макете).
const (
	ProblemTemplate = `<h2>Симптом</h2><p>Что видно: ошибка, жалоба, лог.</p><h2>Причина</h2><p></p><h2>Решение</h2><ol><li></li></ol><h2>Где смотреть</h2><ul><li>Логи / сервис / таблица</li></ul>`
	FixTemplate     = `<h2>Где болит</h2><p>Сервис, место в коде, условие.</p><h2>Как починить</h2><ol><li></li></ol><h2>Как проверить</h2><p></p>`
)

// Access — «Доступ» (встроенный в Паролях и в каждом своём блоке).
func Access() typeModel.Edit {
	return typeModel.Edit{
		Name: "Доступ", Icon: "key", Color: 1, Kind: common.KindFields,
		Fields: []typeModel.Field{
			{Label: "Логин", Kind: typeModel.FieldText},
			{Label: "Пароль", Kind: typeModel.FieldPassword},
			{Label: "Ссылка", Kind: typeModel.FieldURL},
		},
	}
}

// Service — «Сервис (.env)» (встроенный в Паролях): вкладки Тест / Прод.
func Service() typeModel.Edit {
	return typeModel.Edit{
		Name: "Сервис (.env)", Icon: "terminal", Color: 2, Kind: common.KindFields,
		Envs: []string{"Тест", "Прод"},
	}
}

// Document — «Документ» (встроенный в Документации и в каждом своём блоке).
func Document() typeModel.Edit {
	return typeModel.Edit{Name: "Документ", Icon: "note", Color: 6, Kind: common.KindDoc}
}

// Problem — «Проблема» (готовый тип Документации: заготовка + статус; можно менять и удалить).
func Problem() typeModel.Edit {
	return typeModel.Edit{
		Name: "Проблема", Icon: "alert", Color: 7, Kind: common.KindDoc,
		Template: ProblemTemplate, HasStatus: true,
	}
}

// Fix — «Решение» (готовый тип Документации: заготовка).
func Fix() typeModel.Edit {
	return typeModel.Edit{Name: "Решение", Icon: "wrench", Color: 3, Kind: common.KindDoc, Template: FixTemplate}
}
