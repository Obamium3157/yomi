-- +goose Up
CREATE TABLE yomi.account (
    id smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    login text NOT NULL CHECK (length(login) BETWEEN 1 AND 100),
    password_hash text NOT NULL,
    timezone text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE yomi.session (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    account_id smallint NOT NULL REFERENCES yomi.account(id),
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- A shared budget protects the sole account across processes and source IPs.
CREATE TABLE yomi.login_limit (
    id smallint PRIMARY KEY CHECK (id = 1),
    window_start timestamptz NOT NULL,
    attempts integer NOT NULL CHECK (attempts > 0)
);

CREATE TABLE yomi.language (
    id text PRIMARY KEY,
    name text NOT NULL,
    bcp47_tag text,
    direction text NOT NULL CHECK (direction IN ('ltr', 'rtl')),
    analyzer_key text NOT NULL,
    analyzer_config jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(analyzer_config) = 'object'),
    default_writing_mode text NOT NULL CHECK (default_writing_mode IN ('horizontal-tb', 'vertical-rl'))
);

INSERT INTO yomi.language (id, name, bcp47_tag, direction, analyzer_key, default_writing_mode)
VALUES ('ja', 'Japanese', 'ja', 'ltr', 'kagome', 'horizontal-tb');

-- +goose Down
DROP TABLE yomi.language;
DROP TABLE yomi.login_limit;
DROP TABLE yomi.session;
DROP TABLE yomi.account;
