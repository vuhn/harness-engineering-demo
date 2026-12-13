-- +goose Up
CREATE TABLE tenants (
    id         uuid PRIMARY KEY,
    name       text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'deleted')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CHECK ((status = 'deleted') = (deleted_at IS NOT NULL))
);

-- Big features switched per tenant by the platform admin. Today only 'assistant' (AI chat). No row means off.
CREATE TABLE tenant_features (
    tenant_id  uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    feature    text NOT NULL CHECK (char_length(feature) BETWEEN 1 AND 64),
    enabled    boolean NOT NULL DEFAULT false,
    updated_by uuid REFERENCES users (id),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, feature)
);

CREATE TABLE tenant_roles (
    id          uuid NOT NULL,
    tenant_id   uuid NOT NULL REFERENCES tenants (id),
    name        text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    description text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX tenant_roles_name_key ON tenant_roles (tenant_id, lower(name));

-- A member holds exactly one role: a built-in one, or 'custom' with tenant_role_id.
CREATE TABLE tenant_memberships (
    tenant_id      uuid NOT NULL REFERENCES tenants (id),
    user_id        uuid NOT NULL REFERENCES users (id),
    role           text NOT NULL CHECK (role IN ('tenant_admin', 'member', 'custom')),
    tenant_role_id uuid,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, user_id),
    -- NO ACTION: a role cannot be deleted while a member holds it
    FOREIGN KEY (tenant_id, tenant_role_id) REFERENCES tenant_roles (tenant_id, id),
    CHECK ((role = 'custom') = (tenant_role_id IS NOT NULL))
);
CREATE INDEX tenant_memberships_user_idx ON tenant_memberships (user_id);
CREATE INDEX tenant_memberships_role_idx ON tenant_memberships (tenant_id, tenant_role_id)
    WHERE tenant_role_id IS NOT NULL;

-- +goose Down
DROP TABLE tenant_memberships;
DROP TABLE tenant_roles;
DROP TABLE tenant_features;
DROP TABLE tenants;
