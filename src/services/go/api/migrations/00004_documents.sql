-- +goose Up
CREATE TABLE document_items (
    id                 uuid NOT NULL,
    tenant_id          uuid NOT NULL REFERENCES tenants (id),
    kind               text NOT NULL CHECK (kind IN ('root', 'folder', 'file')),
    name               text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 255),
    -- S3 key of the uploaded file, copied from the temporary upload
    path               text,
    content_type       text,
    size_bytes         bigint CHECK (size_bytes >= 0),
    metadata           jsonb NOT NULL DEFAULT '{}',
    index_status       text NOT NULL DEFAULT 'none'
                       CHECK (index_status IN ('none', 'pending', 'indexed', 'no_text', 'failed')),
    -- the owner
    created_by         uuid NOT NULL REFERENCES users (id),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    -- a file has its path, type and size; a folder has none of them
    CHECK (num_nonnulls(path, content_type, size_bytes) = CASE WHEN kind = 'file' THEN 3 ELSE 0 END),
    PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX document_items_path_key ON document_items (path) WHERE path IS NOT NULL;
CREATE UNIQUE INDEX document_items_one_root_key ON document_items (tenant_id) WHERE kind = 'root';
CREATE INDEX document_items_owner_idx ON document_items (tenant_id, created_by) WHERE deleted_at IS NULL;
CREATE INDEX document_items_name_trgm_idx ON document_items USING gin (tenant_id, name gin_trgm_ops)
    WHERE deleted_at IS NULL;

-- Closure table: each item has one row for itself (depth 0) and one for each of its ancestors (depth 1 = parent).
-- Items on different branches have no row.
CREATE TABLE document_item_paths (
    tenant_id     uuid NOT NULL,
    ancestor_id   uuid NOT NULL,
    descendant_id uuid NOT NULL,
    depth         integer NOT NULL CHECK (depth BETWEEN 0 AND 32),
    PRIMARY KEY (tenant_id, ancestor_id, descendant_id),
    FOREIGN KEY (tenant_id, ancestor_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, descendant_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE,
    CHECK ((depth = 0) = (ancestor_id = descendant_id))
);
CREATE INDEX document_item_paths_descendant_idx ON document_item_paths (tenant_id, descendant_id, depth);
-- the parent is the depth 1 row: an item has at most one
CREATE UNIQUE INDEX document_item_paths_parent_key ON document_item_paths (tenant_id, descendant_id) WHERE depth = 1;
CREATE INDEX document_item_paths_children_idx ON document_item_paths (tenant_id, ancestor_id) WHERE depth = 1;

CREATE TABLE document_tags (
    id         uuid NOT NULL,
    tenant_id  uuid NOT NULL REFERENCES tenants (id),
    name       text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 64),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX document_tags_name_key ON document_tags (tenant_id, lower(name));

CREATE TABLE document_item_tags (
    tenant_id        uuid NOT NULL,
    document_item_id uuid NOT NULL,
    document_tag_id  uuid NOT NULL,
    PRIMARY KEY (tenant_id, document_item_id, document_tag_id),
    FOREIGN KEY (tenant_id, document_item_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, document_tag_id) REFERENCES document_tags (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX document_item_tags_tag_idx ON document_item_tags (tenant_id, document_tag_id);

CREATE TABLE document_item_comments (
    id               uuid NOT NULL,
    tenant_id        uuid NOT NULL,
    document_item_id uuid NOT NULL,
    author_id        uuid NOT NULL REFERENCES users (id),
    body             text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 10000),
    created_at       timestamptz NOT NULL DEFAULT now(),
    deleted_at       timestamptz,
    FOREIGN KEY (tenant_id, document_item_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE,
    PRIMARY KEY (tenant_id, id)
);
CREATE INDEX document_item_comments_item_idx ON document_item_comments (tenant_id, document_item_id, created_at, id);

-- +goose Down
DROP TABLE document_item_comments;
DROP TABLE document_item_tags;
DROP TABLE document_tags;
DROP TABLE document_item_paths;
DROP TABLE document_items;
