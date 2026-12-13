-- +goose Up
-- A file waiting in the temporary S3 prefix. Completing the upload copies it, sets document_items.path
-- and deletes this row in the same transaction.
CREATE TABLE temporary_uploads (
    id         uuid NOT NULL,
    tenant_id  uuid NOT NULL REFERENCES tenants (id),
    user_id    uuid NOT NULL REFERENCES users (id),
    path       text NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE INDEX temporary_uploads_expiry_idx ON temporary_uploads (expires_at);

-- +goose Down
DROP TABLE temporary_uploads;
