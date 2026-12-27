-- partner-onboarding schema (ADR 0002). contact_name and contact_email are
-- fictional study data; they never leave this table through an event or a list.

CREATE TABLE partner_applications (
    application_id     text        PRIMARY KEY,
    partner_id         text        NOT NULL,
    legal_name         text        NOT NULL,
    contact_name       text        NOT NULL,
    contact_email      text        NOT NULL,
    country_code       text        NOT NULL CHECK (country_code ~ '^[A-Z]{2}$'),
    lanes              text[]      NOT NULL CHECK (cardinality(lanes) BETWEEN 1 AND 2 AND lanes <@ ARRAY['SELLER','VENDOR']),
    ack_window_minutes integer     CHECK (ack_window_minutes BETWEEN 60 AND 1440),
    agreement_version  text        NOT NULL,
    status             text        NOT NULL CHECK (status IN ('SUBMITTED','UNDER_REVIEW','APPROVED','REJECTED','WITHDRAWN')),
    decision_reason    text,
    submitted_at       timestamptz NOT NULL,
    decided_at         timestamptz,
    version            bigint      NOT NULL CHECK (version >= 1),
    CHECK (('VENDOR' = ANY (lanes)) = (ack_window_minutes IS NOT NULL)),
    CHECK ((status = 'REJECTED') = (decision_reason IS NOT NULL)),
    CHECK ((status IN ('APPROVED','REJECTED')) = (decided_at IS NOT NULL))
);

-- At most one application per partnerId is open or approved (ADR 0002).
CREATE UNIQUE INDEX partner_applications_partner_id_held ON partner_applications (partner_id)
    WHERE status IN ('SUBMITTED','UNDER_REVIEW','APPROVED');
CREATE INDEX partner_applications_list_idx ON partner_applications (submitted_at, application_id);
CREATE INDEX partner_applications_status_list_idx ON partner_applications (status, submitted_at, application_id);

-- Infrastructure tables: idempotency keys and the transactional outbox.
CREATE TABLE idempotency_keys (
    key          text        PRIMARY KEY,
    request_hash text        NOT NULL,
    status       integer     NOT NULL,
    content_type text        NOT NULL,
    body         bytea       NOT NULL,
    created_at   timestamptz NOT NULL
);
CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);

CREATE TABLE outbox_events (
    id           bigserial   PRIMARY KEY,
    event_id     text        NOT NULL UNIQUE,
    topic        text        NOT NULL,
    event_type   text        NOT NULL,
    subject      text        NOT NULL,
    key          bytea       NOT NULL,
    dataschema   text        NOT NULL,
    value        bytea       NOT NULL,
    headers      jsonb       NOT NULL DEFAULT '[]'::jsonb,
    created_at   timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    attempts     integer     NOT NULL DEFAULT 0,
    last_error   text
);
CREATE INDEX outbox_events_unpublished_idx ON outbox_events (id) WHERE published_at IS NULL;
