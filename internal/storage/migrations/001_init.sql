-- Brassbox schema v1 (stage 3). Until v1 release this file is edited in place.
-- ids: UUID v7 as BLOB(16); dates: unix ms INTEGER; flags: INTEGER 0/1.
-- name_norm: lower case + yo->e (Go Norm), for unique checks and search.

CREATE TABLE block (
    id         BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    name       TEXT    NOT NULL,
    name_norm  TEXT    NOT NULL UNIQUE,
    icon       TEXT    NOT NULL,
    color      INTEGER NOT NULL,
    kind       TEXT    NOT NULL CHECK (kind IN ('fields', 'doc', 'mixed')),
    sort       INTEGER NOT NULL,
    is_system  INTEGER NOT NULL DEFAULT 0 CHECK (is_system IN (0, 1)),
    settings   TEXT    NOT NULL DEFAULT '{}',
    created_at INTEGER NOT NULL
);

CREATE TABLE item_type (
    id         BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    block_id   BLOB    NOT NULL REFERENCES block (id) ON DELETE CASCADE,
    name       TEXT    NOT NULL,
    icon       TEXT    NOT NULL,
    color      INTEGER NOT NULL,
    kind       TEXT    NOT NULL CHECK (kind IN ('fields', 'doc')),
    template   TEXT    NOT NULL DEFAULT '',
    has_status INTEGER NOT NULL DEFAULT 0 CHECK (has_status IN (0, 1)),
    is_system  INTEGER NOT NULL DEFAULT 0 CHECK (is_system IN (0, 1)),
    sort       INTEGER NOT NULL,
    UNIQUE (id, block_id)
);
CREATE INDEX item_type_block ON item_type (block_id, sort);

CREATE TABLE type_section (
    id      BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    type_id BLOB    NOT NULL REFERENCES item_type (id) ON DELETE CASCADE,
    name    TEXT    NOT NULL,
    sort    INTEGER NOT NULL
);
CREATE INDEX type_section_type ON type_section (type_id, sort);

CREATE TABLE type_field (
    id              BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    type_section_id BLOB    NOT NULL REFERENCES type_section (id) ON DELETE CASCADE,
    label           TEXT    NOT NULL,
    kind            TEXT    NOT NULL CHECK (kind IN ('text', 'password', 'url', 'path', 'note', 'config')),
    sort            INTEGER NOT NULL
);
CREATE INDEX type_field_section ON type_field (type_section_id, sort);

CREATE TABLE folder (
    id        BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    block_id  BLOB    NOT NULL REFERENCES block (id),
    parent_id BLOB    REFERENCES folder (id),
    name      TEXT    NOT NULL,
    name_norm TEXT    NOT NULL,
    sort      INTEGER NOT NULL,
    UNIQUE (id, block_id)
);
-- one name per parent; top level (parent_id NULL) is compared as empty blob
CREATE UNIQUE INDEX folder_name ON folder (block_id, ifnull(parent_id, x''), name_norm);
CREATE INDEX folder_parent ON folder (parent_id);

-- seq: explicit rowid for item_fts (VACUUM may renumber an implicit rowid)
CREATE TABLE item (
    seq        INTEGER PRIMARY KEY,
    id         BLOB    NOT NULL UNIQUE CHECK (length(id) = 16),
    block_id   BLOB    NOT NULL REFERENCES block (id),
    folder_id  BLOB,
    type_id    BLOB    NOT NULL,
    name       TEXT    NOT NULL,
    name_norm  TEXT    NOT NULL,
    favorite   INTEGER NOT NULL DEFAULT 0 CHECK (favorite IN (0, 1)),
    status     TEXT    CHECK (status IS NULL OR status IN ('open', 'done')),
    sort       INTEGER NOT NULL,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    -- an item never leaves its block: folder and type must belong to the same block
    FOREIGN KEY (folder_id, block_id) REFERENCES folder (id, block_id),
    FOREIGN KEY (type_id, block_id) REFERENCES item_type (id, block_id)
);
CREATE INDEX item_block_folder ON item (block_id, folder_id, sort);
CREATE INDEX item_folder ON item (folder_id);
CREATE INDEX item_type_ref ON item (type_id);

CREATE TABLE section (
    id      BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    item_id BLOB    NOT NULL REFERENCES item (id) ON DELETE CASCADE,
    name    TEXT    NOT NULL,
    sort    INTEGER NOT NULL
);
CREATE INDEX section_item ON section (item_id, sort);

CREATE TABLE field (
    id         BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    section_id BLOB    NOT NULL REFERENCES section (id) ON DELETE CASCADE,
    label      TEXT    NOT NULL,
    kind       TEXT    NOT NULL CHECK (kind IN ('text', 'password', 'url', 'path', 'note', 'config')),
    value      TEXT,
    secret     BLOB,
    sort       INTEGER NOT NULL,
    -- password keeps only the cipher, every other kind keeps only plain value
    CHECK ((kind = 'password' AND secret IS NOT NULL AND value IS NULL)
        OR (kind <> 'password' AND value IS NOT NULL AND secret IS NULL))
);
CREATE INDEX field_section ON field (section_id, sort);

CREATE TABLE document (
    item_id BLOB NOT NULL PRIMARY KEY REFERENCES item (id) ON DELETE CASCADE,
    body    TEXT NOT NULL DEFAULT '',
    plain   TEXT NOT NULL DEFAULT ''
);

CREATE TABLE image (
    id         BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    item_id    BLOB    NOT NULL REFERENCES item (id) ON DELETE CASCADE,
    block_id   BLOB    NOT NULL REFERENCES block (id),
    mime       TEXT    NOT NULL,
    width      INTEGER NOT NULL,
    height     INTEGER NOT NULL,
    size       INTEGER NOT NULL,
    orig_size  INTEGER NOT NULL,
    data       BLOB    NOT NULL,
    thumb      BLOB,
    created_at INTEGER NOT NULL
);
CREATE INDEX image_item ON image (item_id);
CREATE INDEX image_block ON image (block_id);

CREATE TABLE file (
    id         BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    item_id    BLOB    NOT NULL REFERENCES item (id) ON DELETE CASCADE,
    block_id   BLOB    NOT NULL REFERENCES block (id),
    name       TEXT    NOT NULL,
    mime       TEXT    NOT NULL,
    size       INTEGER NOT NULL,
    orig_size  INTEGER NOT NULL,
    compressed INTEGER NOT NULL DEFAULT 0 CHECK (compressed IN (0, 1)),
    data       BLOB    NOT NULL,
    created_at INTEGER NOT NULL
);
CREATE INDEX file_item ON file (item_id);
CREATE INDEX file_block ON file (block_id);

-- full text search: index only (no copy of text), rowid = item.seq
CREATE VIRTUAL TABLE item_fts USING fts5 (
    title,
    body,
    tokenize = 'trigram',
    content = '',
    contentless_delete = 1
);
