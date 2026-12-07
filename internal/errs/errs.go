// Package errs — ошибки приложения: код (для логов и фронта) + русский текст (для экрана).
package errs

import "errors"

// Err — код ошибки (латиница, для логов и фронта).
type Err string

func (e Err) Error() string {
	return string(e)
}

// Общие ошибки. Новые — добавлять сюда и в texts.
const (
	Internal       = Err("internal")
	InvalidRequest = Err("invalid_request")
	ObjectNotFound = Err("object_not_found")
	NotImplemented = Err("not_implemented")
)

// Ключи и замки (этап 1).
const (
	KeyNotFound      = Err("key_not_found")
	KeyUnreadable    = Err("key_unreadable")
	KeyExists        = Err("key_exists")
	KeyWrong         = Err("key_wrong")
	PVKeyInvalid     = Err("pvkey_invalid")
	PasswordWrong    = Err("password_wrong")
	PasswordLocked   = Err("password_locked")
	PasswordNotSet   = Err("password_not_set")
	PasswordTooShort = Err("password_too_short")
	VaultInvalid     = Err("vault_invalid")
	VaultDamaged     = Err("vault_damaged")
	VaultExists      = Err("vault_exists")
)

// Хранилище (этап 2).
const (
	VaultCorrupt = Err("vault_corrupt")
	VaultTooNew  = Err("vault_too_new")
	VaultNotOpen = Err("vault_not_open")
)

// Блоки, типы, папки (этап 3а).
const (
	NameEmpty       = Err("name_empty")
	NameTooLong     = Err("name_too_long")
	NameTaken       = Err("name_taken")
	IconInvalid     = Err("icon_invalid")
	ColorInvalid    = Err("color_invalid")
	SettingsInvalid = Err("settings_invalid")
	BlockSystem     = Err("block_system")
	BlockNotEmpty   = Err("block_not_empty")
	KindNotAllowed  = Err("kind_not_allowed")
	TypeBuiltin     = Err("type_builtin")
	TypeKindLocked  = Err("type_kind_locked")
	TypeFieldsDoc   = Err("type_fields_doc")
	EnvDuplicate    = Err("env_duplicate")
	FieldKind       = Err("field_kind")
	TemplateTooBig  = Err("template_too_big")
	FolderCycle     = Err("folder_cycle")
	FolderTarget    = Err("folder_target")
	OrderMismatch   = Err("order_mismatch")
)

// texts — текст для пользователя по коду. Коротко, без технических деталей.
var texts = map[Err]string{ //nolint:gosec // G101: user-facing texts, not credentials
	Internal:       "Что-то пошло не так. Подробности — в журнале.",
	InvalidRequest: "Неверные данные.",
	ObjectNotFound: "Не найдено.",
	NotImplemented: "Пока не сделано.",

	KeyNotFound:      "Мастер-ключ на этом компьютере не найден.",
	KeyUnreadable:    "Мастер-ключ на этом компьютере не открывается. Загрузите копию ключа (.pvkey).",
	KeyExists:        "Мастер-ключ уже есть — новый не создаём, чтобы не потерять доступ к данным.",
	KeyWrong:         "Ключ не подходит к этому хранилищу.",
	PVKeyInvalid:     "Это не копия ключа Brassbox, или файл повреждён.",
	PasswordWrong:    "Неверный пароль.",
	PasswordLocked:   "Пароль заблокирован после 5 неверных попыток. Откройте хранилище копией ключа (.pvkey) и задайте новый пароль.",
	PasswordNotSet:   "Пароль для этого хранилища не задан.",
	PasswordTooShort: "Пароль слишком короткий.",
	VaultInvalid:     "Это не хранилище Brassbox.",
	VaultDamaged:     "Заголовок хранилища повреждён. Восстановите хранилище из копии.",
	VaultExists:      "Такой файл уже есть — не перезаписываем.",

	VaultCorrupt: "Хранилище повреждено. Восстановите его из копии.",
	VaultTooNew:  "Хранилище создано более новой версией Brassbox. Обновите программу.",
	VaultNotOpen: "Хранилище не открыто.",

	NameEmpty:       "Введите название.",
	NameTooLong:     "Название слишком длинное (можно до 200 символов).",
	NameTaken:       "Такое название уже есть.",
	IconInvalid:     "Такого значка нет.",
	ColorInvalid:    "Такого цвета нет.",
	SettingsInvalid: "Настройки блока не сохранились: неверный формат.",
	BlockSystem:     "Встроенный блок нельзя переименовать или удалить.",
	BlockNotEmpty:   "Удалить можно только пустой блок: сначала уберите из него папки и записи.",
	KindNotAllowed:  "В этом блоке такой вид записей нельзя.",
	TypeBuiltin:     "Встроенный тип нельзя удалить или сменить ему вид.",
	TypeKindLocked:  "Вид нельзя сменить: у типа уже есть записи.",
	TypeFieldsDoc:   "У страницы нет полей и окружений, а у записи с полями — заготовки и статуса.",
	EnvDuplicate:    "Окружения повторяются.",
	FieldKind:       "Такого вида поля нет.",
	TemplateTooBig:  "Текст слишком большой (можно до 5 МБ).",
	FolderCycle:     "Папку нельзя перенести в саму себя или во вложенную папку.",
	FolderTarget:    "Выберите другую папку этого блока.",
	OrderMismatch:   "Порядок устарел — обновите список и попробуйте ещё раз.",
}

// ErrFull — ошибка с пояснением для журнала (Desc на экран не выводится).
type ErrFull struct {
	Err  Err
	Desc string
}

func (e ErrFull) Error() string {
	return e.Err.Error() + ", desc: " + e.Desc
}

func (e ErrFull) Unwrap() error {
	return e.Err
}

// Code — код ошибки из цепочки; незнакомая ошибка — Internal.
func Code(err error) Err {
	if e, ok := errors.AsType[Err](err); ok {
		return e
	}
	if e, ok := errors.AsType[ErrFull](err); ok {
		return e.Err
	}
	return Internal
}

// Text — русский текст для экрана; незнакомая ошибка — текст Internal.
func Text(err error) string {
	if t, ok := texts[Code(err)]; ok {
		return t
	}
	return texts[Internal]
}
