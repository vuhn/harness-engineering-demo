-- +goose Up
-- Derived data: rebuilt from the files by reindexing.
CREATE TABLE document_item_chunks (
    tenant_id        uuid NOT NULL,
    document_item_id uuid NOT NULL,
    ordinal          integer NOT NULL CHECK (ordinal >= 0),
    page             integer CHECK (page >= 1),
    content          text NOT NULL,
    content_hash     text NOT NULL,
    embedding        vector(1024) NOT NULL,
    embedding_model  text NOT NULL,
    PRIMARY KEY (tenant_id, document_item_id, ordinal),
    FOREIGN KEY (tenant_id, document_item_id) REFERENCES document_items (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX document_item_chunks_embedding_idx ON document_item_chunks USING hnsw (embedding vector_cosine_ops);

-- +goose Down
DROP TABLE document_item_chunks;
