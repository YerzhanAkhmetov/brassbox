package storage

import (
	"context"
	"database/sql"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"brassbox/internal/service/crypto"
)

// schemaDB — пустая зашифрованная база со схемой программы (001_init.sql).
func schemaDB(t *testing.T) *sql.DB {
	t.Helper()
	db := openT(t, newFile(t, t.TempDir()), crypto.NewKey())
	list, err := Migrations()
	require.NoError(t, err)
	require.NotEmpty(t, list)
	require.NoError(t, Migrate(context.Background(), db, list))
	return db
}

// execN — выполнить q с параметрами ?1…?N: ?k = id(k), ?12 = id(100). Драйвер требует ровно N.
func execN(db *sql.DB, q string) (sql.Result, error) {
	n := 0
	for _, m := range paramRe.FindAllStringSubmatch(q, -1) {
		k, _ := strconv.Atoi(m[1])
		n = max(n, k)
	}
	args := make([]any, n)
	for i := range n {
		args[i] = id(byte(i + 1))
	}
	if n >= 12 {
		args[11] = id(100)
	}
	return db.Exec(q, args...)
}

var paramRe = regexp.MustCompile(`\?(\d+)`)

func id(b byte) []byte {
	out := make([]byte, 16)
	out[15] = b
	return out
}

// seedSchema — два блока, по типу и папке в каждом, запись в первом.
func seedSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, q := range []string{
		`INSERT INTO block (id, name, name_norm, icon, color, kind, sort, created_at) VALUES (?1, 'A', 'a', 'key', 1, 'mixed', 1, 1)`,
		`INSERT INTO block (id, name, name_norm, icon, color, kind, sort, created_at) VALUES (?2, 'B', 'b', 'key', 1, 'mixed', 2, 1)`,
		`INSERT INTO item_type (id, block_id, name, icon, color, kind, sort) VALUES (?3, ?1, 'T', 'key', 1, 'fields', 1)`,
		`INSERT INTO item_type (id, block_id, name, icon, color, kind, sort) VALUES (?4, ?2, 'T', 'key', 1, 'fields', 1)`,
		`INSERT INTO folder (id, block_id, name, name_norm, sort) VALUES (?5, ?1, 'F', 'f', 1)`,
		`INSERT INTO folder (id, block_id, name, name_norm, sort) VALUES (?6, ?2, 'F', 'f', 1)`,
		`INSERT INTO item (id, block_id, folder_id, type_id, name, name_norm, sort, created_at, updated_at) VALUES (?7, ?1, ?5, ?3, 'I', 'i', 1, 1, 1)`,
		`INSERT INTO section (id, item_id, name, sort) VALUES (?8, ?7, 'S', 1)`,
		`INSERT INTO field (id, section_id, label, kind, value, sort) VALUES (?9, ?8, 'L', 'text', 'v', 1)`,
		`INSERT INTO document (item_id, body, plain) VALUES (?7, '<p>x</p>', 'x')`,
		`INSERT INTO image (id, item_id, block_id, mime, width, height, size, orig_size, data, created_at) VALUES (?10, ?7, ?1, 'image/png', 1, 1, 1, 1, x'00', 1)`,
		`INSERT INTO file (id, item_id, block_id, name, mime, size, orig_size, data, created_at) VALUES (?11, ?7, ?1, 'a.txt', 'text/plain', 1, 1, x'00', 1)`,
	} {
		_, err := execN(db, q)
		require.NoError(t, err, q)
	}
}

func TestSchemaMigrates(t *testing.T) {
	db := schemaDB(t)
	v, err := Version(context.Background(), db)
	require.NoError(t, err)
	list, err := Migrations()
	require.NoError(t, err)
	assert.Equal(t, len(list), v)
	assert.Equal(t, "1", pragma(t, db, "foreign_keys"), "без foreign_keys правила схемы не работают")
}

// TestSchemaRules — правила, которые держит сама база (на случай ошибки в коде).
// Параметры: ?1 блок A, ?2 блок B, ?3 тип A, ?4 тип B, ?5 папка A, ?6 папка B, ?7 запись, ?8 секция, ?12 новый id.
func TestSchemaRules(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		ok   bool
	}{
		// ---- запись не уходит в чужой блок ----
		{"запись блока A в папке блока B", `INSERT INTO item (id, block_id, folder_id, type_id, name, name_norm, sort, created_at, updated_at) VALUES (?12, ?1, ?6, ?3, 'x', 'x', 2, 1, 1)`, false},
		{"запись блока A с типом блока B", `INSERT INTO item (id, block_id, type_id, name, name_norm, sort, created_at, updated_at) VALUES (?12, ?1, ?4, 'x', 'x', 2, 1, 1)`, false},
		{"запись без папки — можно", `INSERT INTO item (id, block_id, type_id, name, name_norm, sort, created_at, updated_at) VALUES (?12, ?1, ?3, 'x', 'x', 2, 1, 1)`, true},
		{"перенос записи в папку чужого блока", `UPDATE item SET folder_id = ?6 WHERE id = ?7`, false},
		{"статус не из списка", `INSERT INTO item (id, block_id, type_id, name, name_norm, status, sort, created_at, updated_at) VALUES (?12, ?1, ?3, 'x', 'x', 'wip', 2, 1, 1)`, false},
		// ---- поле: пароль только шифром, остальное только текстом ----
		{"пароль открытым текстом", `INSERT INTO field (id, section_id, label, kind, value, sort) VALUES (?12, ?8, 'P', 'password', 'qwerty', 2)`, false},
		{"пароль шифром", `INSERT INTO field (id, section_id, label, kind, secret, sort) VALUES (?12, ?8, 'P', 'password', x'01', 2)`, true},
		{"текст шифром", `INSERT INTO field (id, section_id, label, kind, secret, sort) VALUES (?12, ?8, 'L', 'text', x'01', 2)`, false},
		{"и то и другое", `INSERT INTO field (id, section_id, label, kind, value, secret, sort) VALUES (?12, ?8, 'L', 'text', 'v', x'01', 2)`, false},
		{"ни того ни другого", `INSERT INTO field (id, section_id, label, kind, sort) VALUES (?12, ?8, 'L', 'text', 2)`, false},
		{"вид поля не из списка", `INSERT INTO field (id, section_id, label, kind, value, sort) VALUES (?12, ?8, 'L', 'card', 'v', 2)`, false},
		// ---- имена ----
		{"папка с тем же именем наверху", `INSERT INTO folder (id, block_id, name, name_norm, sort) VALUES (?12, ?1, 'f', 'f', 2)`, false},
		{"папка «f» в блоке B второй раз (первая — в seed, рядом с «F» блока A)", `INSERT INTO folder (id, block_id, name, name_norm, sort) VALUES (?12, ?2, 'f', 'f', 2)`, false},
		{"папка с тем же именем внутри папки — можно", `INSERT INTO folder (id, block_id, parent_id, name, name_norm, sort) VALUES (?12, ?1, ?5, 'F', 'f', 1)`, true},
		{"блок с тем же именем", `INSERT INTO block (id, name, name_norm, icon, color, kind, sort, created_at) VALUES (?12, 'а', 'a', 'key', 1, 'mixed', 3, 1)`, false},
		{"вид блока не из списка", `INSERT INTO block (id, name, name_norm, icon, color, kind, sort, created_at) VALUES (?12, 'C', 'c', 'key', 1, 'cards', 3, 1)`, false},
		{"id не 16 байт", `INSERT INTO block (id, name, name_norm, icon, color, kind, sort, created_at) VALUES (x'01', 'C', 'c', 'key', 1, 'mixed', 3, 1)`, false},
		// ---- удаление ----
		{"блок с папками не удалить", `DELETE FROM block WHERE id = ?2`, false},
		{"папку с записью не удалить", `DELETE FROM folder WHERE id = ?5`, false},
		{"тип с записью не удалить", `DELETE FROM item_type WHERE id = ?3`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := schemaDB(t)
			seedSchema(t, db)
			_, err := execN(db, c.sql)
			if c.ok {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

// TestSchemaCascade — удаление записи уносит поля, документ, картинки, файлы.
func TestSchemaCascade(t *testing.T) {
	db := schemaDB(t)
	seedSchema(t, db)
	_, err := db.Exec(`DELETE FROM item WHERE id = ?`, id(7))
	require.NoError(t, err)
	for _, table := range []string{"section", "field", "document", "image", "file"} {
		var n int
		require.NoError(t, db.QueryRow("SELECT count(*) FROM "+table).Scan(&n))
		assert.Zero(t, n, table)
	}
	// блок без папок и записей удаляется вместе с типами
	_, err = db.Exec(`DELETE FROM folder`)
	require.NoError(t, err)
	_, err = db.Exec(`DELETE FROM block WHERE id = ?`, id(2))
	require.NoError(t, err)
	var n int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM item_type WHERE block_id = ?`, id(2)).Scan(&n))
	assert.Zero(t, n)
}

// TestSchemaSearchRowid — строка поиска привязана к item.seq и переживает VACUUM.
func TestSchemaSearchRowid(t *testing.T) {
	db := schemaDB(t)
	seedSchema(t, db)
	var seq int64
	require.NoError(t, db.QueryRow(`SELECT seq FROM item WHERE id = ?`, id(7)).Scan(&seq))
	_, err := db.Exec(`INSERT INTO item_fts (rowid, title, body) VALUES (?, 'пароль от почты', '')`, seq)
	require.NoError(t, err)

	// удалить запись перед ней, чтобы VACUUM было что перенумеровать (если бы rowid был скрытым)
	_, err = db.Exec(`INSERT INTO item (id, block_id, type_id, name, name_norm, sort, created_at, updated_at) VALUES (?, ?, ?, 'z', 'z', 0, 1, 1)`, id(50), id(1), id(3))
	require.NoError(t, err)
	_, err = db.Exec(`VACUUM`)
	require.NoError(t, err)

	var got []byte
	require.NoError(t, db.QueryRow(`SELECT i.id FROM item_fts f JOIN item i ON i.seq = f.rowid WHERE item_fts MATCH '"арол"'`).Scan(&got))
	assert.Equal(t, id(7), got)

	_, err = db.Exec(`DELETE FROM item_fts WHERE rowid = ?`, seq)
	require.NoError(t, err, "contentless_delete: строку поиска можно удалить по rowid")
}
