-- +goose Up
CREATE TABLE assistant_conversations (
    id         uuid NOT NULL,
    tenant_id  uuid NOT NULL REFERENCES tenants (id),
    user_id    uuid NOT NULL REFERENCES users (id),
    title      text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE INDEX assistant_conversations_user_idx ON assistant_conversations (tenant_id, user_id, updated_at DESC, id);

CREATE TABLE assistant_messages (
    id                      uuid NOT NULL,
    tenant_id               uuid NOT NULL,
    conversation_id         uuid NOT NULL,
    role                    text NOT NULL CHECK (role IN ('user', 'assistant')),
    content                 text NOT NULL,
    cited_document_item_ids uuid[] NOT NULL DEFAULT '{}',
    -- web and outside-tool sources with their URLs, kept apart from internal citations
    external_sources        jsonb NOT NULL DEFAULT '[]',
    created_at              timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, conversation_id, created_at, id),
    FOREIGN KEY (tenant_id, conversation_id)
        REFERENCES assistant_conversations (tenant_id, id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE assistant_messages;
DROP TABLE assistant_conversations;
