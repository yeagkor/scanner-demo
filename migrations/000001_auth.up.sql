CREATE TABLE users (
    user_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    referrer_id BIGINT,

    email TEXT NOT NULL,
    passhash BYTEA NOT NULL,

    telegram_linked BOOLEAN NOT NULL DEFAULT false,
    telegram_user_id BIGINT,
    telegram_chat_id BIGINT,
    telegram_username TEXT,
    telegram_linked_at TIMESTAMPTZ,

    totp_secret BYTEA,
    totp_enabled BOOLEAN DEFAULT FALSE,

    is_admin BOOLEAN NOT NULL DEFAULT false,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uq_users_email
        UNIQUE (email),
    CONSTRAINT uq_users_telegram_chat_id
        UNIQUE (telegram_chat_id)
);

ALTER TABLE users ADD CONSTRAINT fk_users_referrer
    FOREIGN KEY (referrer_id) REFERENCES users(user_id) ON DELETE SET NULL;

CREATE INDEX idx_users_email
    ON users (email);

CREATE UNIQUE INDEX uq_users_telegram_user_id
    ON users (telegram_user_id) WHERE telegram_user_id IS NOT NULL;

CREATE TABLE sessions (
    session_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,

    created_ip INET NOT NULL,
    last_ip INET NOT NULL,
    browser VARCHAR(64) NOT NULL DEFAULT 'Unknown',
    os VARCHAR(64) NOT NULL DEFAULT 'Unknown',

    revoked_at TIMESTAMPTZ,

    revoked_reason TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_sessions_user FOREIGN KEY (user_id)
        REFERENCES users(user_id) ON DELETE CASCADE,

    CONSTRAINT chk_sessions_revoked_reason
        CHECK (revoked_reason IN ('expired', 'logout', 'password_changed',
                                  'sessions_limit', 'revoked_by_user', 'revoked_by_admin'))
);

CREATE INDEX idx_sessions_user_id
    ON sessions (user_id);

CREATE INDEX idx_sessions_active
    ON sessions (user_id)
    WHERE revoked_at IS NULL;

CREATE INDEX idx_sessions_delete_old
    ON sessions (revoked_at)
    WHERE revoked_at IS NOT NULL;

CREATE TABLE refresh_tokens (
    token_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    session_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,

    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,

    revoked_reason TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_refresh_tokens_session FOREIGN KEY (session_id)
        REFERENCES sessions(session_id) ON DELETE CASCADE,
    CONSTRAINT fk_refresh_tokens_user FOREIGN KEY (user_id)
      REFERENCES users(user_id) ON DELETE CASCADE,

    CONSTRAINT chk_refresh_tokens_revoked_reason
        CHECK (revoked_reason IN ('expired', 'refreshed', 'logout', 'password_changed',
                                  'sessions_limit', 'revoked_by_user', 'revoked_by_admin'))
);

CREATE INDEX idx_refresh_tokens_session_id
    ON refresh_tokens (session_id);

CREATE INDEX idx_refresh_tokens_user_id
    ON refresh_tokens (user_id);

CREATE INDEX idx_refresh_tokens_active
    ON refresh_tokens (user_id)
    WHERE revoked_at IS NULL;

CREATE INDEX idx_refresh_tokens_session_active_exp
    ON refresh_tokens (session_id, expires_at, created_at)
    WHERE revoked_at IS NULL;

CREATE INDEX idx_refresh_tokens_set_revoked
    ON refresh_tokens (expires_at)
    WHERE revoked_at IS NULL;

CREATE INDEX idx_refresh_tokens_delete_old
    ON refresh_tokens (revoked_at)
    WHERE revoked_at IS NOT NULL;

CREATE TABLE pending_registrations (
    registration_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    referrer_id BIGINT,

    email TEXT NOT NULL,
    passhash BYTEA NOT NULL,

    confirmation_code TEXT NOT NULL,
    code_expires_at TIMESTAMPTZ NOT NULL,

    status VARCHAR(32) NOT NULL DEFAULT 'pending',

    failed_attempts INT NOT NULL DEFAULT 0,
    resend_count INT NOT NULL DEFAULT 0,

    last_attempt_at TIMESTAMPTZ,
    last_resend_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,

    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    cancellation_reason TEXT,

    CONSTRAINT fk_pending_registrations_referrer FOREIGN KEY (referrer_id)
        REFERENCES users(user_id) ON DELETE SET NULL,

    CONSTRAINT chk_pending_registration_status
       CHECK (status IN ('pending', 'confirmed', 'cancelled'))
);

CREATE TABLE pending_resets (
    reset_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,
    token_hash BYTEA NOT NULL,

    status VARCHAR(32) NOT NULL DEFAULT 'pending',

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,

    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    cancellation_reason TEXT,

    CONSTRAINT fk_pending_resets_user FOREIGN KEY (user_id)
        REFERENCES users(user_id) ON DELETE CASCADE,

    CONSTRAINT chk_pending_resets_status
        CHECK (status IN ('pending', 'confirmed', 'cancelled'))
);

CREATE UNIQUE INDEX uq_pending_resets_token_hash
    ON pending_resets (token_hash);

CREATE TABLE pending_totp_enablings (
    enabling_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,
    totp_secret BYTEA,

    confirmation_code TEXT NOT NULL,
    code_expires_at TIMESTAMPTZ NOT NULL,

    status VARCHAR(32) NOT NULL DEFAULT 'pending',

    failed_attempts INT NOT NULL DEFAULT 0,
    resend_count INT NOT NULL DEFAULT 0,

    last_attempt_at TIMESTAMPTZ,
    last_resend_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,

    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    cancellation_reason TEXT,

    CONSTRAINT fk_pending_totp_enablings_user FOREIGN KEY (user_id)
        REFERENCES users(user_id) ON DELETE CASCADE,

    CONSTRAINT chk_pending_totp_enablings_status
       CHECK (status IN ('pending', 'confirmed', 'cancelled'))
);

CREATE UNIQUE INDEX uq_pending_totp_enablings_for_user
    ON pending_totp_enablings (user_id)
    WHERE status = 'pending';

CREATE TABLE pending_totp_disablings (
    disabling_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,

    confirmation_code TEXT NOT NULL,
    code_expires_at TIMESTAMPTZ NOT NULL,

    status VARCHAR(32) NOT NULL DEFAULT 'pending',

    failed_attempts INT NOT NULL DEFAULT 0,
    resend_count INT NOT NULL DEFAULT 0,

    last_attempt_at TIMESTAMPTZ,
    last_resend_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,

    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    cancellation_reason TEXT,

    CONSTRAINT fk_pending_totp_disablings_user FOREIGN KEY (user_id)
        REFERENCES users(user_id) ON DELETE CASCADE,

    CONSTRAINT chk_pending_totp_disablings_status
        CHECK (status IN ('pending', 'confirmed', 'cancelled'))
);

CREATE UNIQUE INDEX uq_pending_totp_disablings_for_user
    ON pending_totp_disablings (user_id)
    WHERE status = 'pending';

CREATE TABLE pending_telegram_links (
    link_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,

    token_hash BYTEA NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,

    CONSTRAINT fk_pending_telegram_links_user FOREIGN KEY (user_id)
        REFERENCES users(user_id) ON DELETE CASCADE,
    CONSTRAINT chk_pending_telegram_links_status
        CHECK (status IN ('pending', 'confirmed', 'cancelled'))
);

CREATE UNIQUE INDEX uq_pending_telegram_links_token_hash
    ON pending_telegram_links (token_hash);

CREATE UNIQUE INDEX uq_pending_telegram_links_user_pending
    ON pending_telegram_links (user_id)
    WHERE status = 'pending';

CREATE INDEX idx_pending_telegram_links_pending_expires
    ON pending_telegram_links (expires_at)
    WHERE status = 'pending';

CREATE TABLE telegram_unlink_outbox (
    outbox_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,

    retry_count BIGINT NOT NULL DEFAULT 0,
    last_error TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_retry_at TIMESTAMPTZ,
    processed_at TIMESTAMPTZ,

    CONSTRAINT fk_telegram_unlink_outbox_user FOREIGN KEY (user_id)
       REFERENCES users(user_id) ON DELETE CASCADE
);

CREATE INDEX idx_telegram_unlink_outbox_unprocessed
    ON telegram_unlink_outbox (processed_at, created_at ASC)
    WHERE processed_at IS NULL;
