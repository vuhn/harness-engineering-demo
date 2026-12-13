-- +goose Up
-- Work queue, events carry IDs only. The relay deletes a row once it is sent, so the table stays small.
CREATE TABLE outbox_events (
    id           uuid PRIMARY KEY,
    tenant_id    uuid NOT NULL,
    event_type   text NOT NULL CHECK (char_length(event_type) BETWEEN 1 AND 64),
    payload      jsonb NOT NULL,
    available_at timestamptz NOT NULL DEFAULT now(),
    attempts     integer NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now()
) WITH (autovacuum_vacuum_scale_factor = 0.01);
CREATE INDEX outbox_events_due_idx ON outbox_events (available_at, id);

-- +goose Down
DROP TABLE outbox_events;
