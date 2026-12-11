CREATE TABLE payments (
    payment_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,
    subscription_id BIGINT NOT NULL,

    status VARCHAR(32) NOT NULL,
    type VARCHAR(32) NOT NULL,
    provider VARCHAR(64) NOT NULL,

    amount NUMERIC(12,2) NOT NULL,
    currency VARCHAR(8) NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    next_check_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    paid_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,

    provider_created_at TIMESTAMPTZ,
    provider_expires_at TIMESTAMPTZ,

    cancellation_reason TEXT,

    CONSTRAINT fk_payments_user FOREIGN KEY (user_id)
      REFERENCES users(user_id) ON DELETE RESTRICT ,
    CONSTRAINT fk_payments_subscription FOREIGN KEY (subscription_id)
      REFERENCES user_subscriptions(subscription_id) ON DELETE SET NULL,

    CONSTRAINT chk_payments_status
      CHECK (status IN ('pending', 'partial_paid', 'paid', 'cancelled')),
    CONSTRAINT chk_payments_type
      CHECK (type IN ('crypto')),
    CONSTRAINT chk_payments_amount CHECK (amount >= 0)
);

CREATE UNIQUE INDEX idx_unique_active_payment_per_user
    ON payments (user_id)
    WHERE status IN ('pending', 'partial_paid');

CREATE INDEX idx_payments_user_id_created_at
    ON payments (user_id, created_at DESC);

CREATE INDEX idx_payments_subscription_id
    ON payments (subscription_id);

CREATE INDEX idx_payments_status
    ON payments (status);

CREATE INDEX idx_payments_type
    ON payments (type);

CREATE TABLE crypto_payments (
    payment_id BIGINT PRIMARY KEY,

    uuid VARCHAR(128) NOT NULL,
    to_address VARCHAR(128),
    link TEXT,

    amount_crypto NUMERIC(24,8),
    amount_usd NUMERIC(12,2),
    amount_fiat NUMERIC(12,2),
    fiat VARCHAR(8),

    amount_to_pay NUMERIC(24,8),
    amount_to_pay_usd NUMERIC(12,2),
    amount_paid NUMERIC(24,8),
    amount_paid_usd NUMERIC(12,2),

    fee NUMERIC(12,2),
    fee_usd NUMERIC(12,2),
    service_fee NUMERIC(12,2),
    service_fee_usd NUMERIC(12,2),

    crypto_currency VARCHAR(16),
    crypto_network VARCHAR(16),

    provider_data JSONB NOT NULL DEFAULT '{}'::jsonb,

    CONSTRAINT fk_crypto_payment FOREIGN KEY (payment_id)
        REFERENCES payments(payment_id) ON DELETE CASCADE,

    CONSTRAINT chk_crypto_amount_crypto CHECK (amount_crypto >= 0),
    CONSTRAINT chk_crypto_amount_usd CHECK (amount_usd >= 0),
    CONSTRAINT chk_crypto_amount_fiat CHECK (amount_fiat >= 0),
    CONSTRAINT chk_crypto_amount_to_pay CHECK (amount_to_pay >= 0),
    CONSTRAINT chk_crypto_amount_to_pay_usd CHECK (amount_to_pay_usd >= 0),
    CONSTRAINT chk_crypto_amount_paid CHECK (amount_paid >= 0),
    CONSTRAINT chk_crypto_amount_paid_usd CHECK (amount_paid_usd >= 0),
    CONSTRAINT chk_crypto_fee CHECK (fee >= 0),
    CONSTRAINT chk_crypto_fee_usd CHECK (fee_usd >= 0),
    CONSTRAINT chk_crypto_service_fee CHECK (service_fee >= 0),
    CONSTRAINT chk_crypto_service_fee_usd CHECK (service_fee_usd >= 0)
);

CREATE INDEX idx_crypto_payments_uuid
    ON crypto_payments (uuid);

CREATE TABLE payment_subscription_outbox (
    outbox_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    payment_id BIGINT NOT NULL,
    subscription_id BIGINT NOT NULL,

    event VARCHAR(32) NOT NULL,

    retry_count BIGINT NOT NULL DEFAULT 0,
    last_error TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_retry_at TIMESTAMPTZ,
    processed_at TIMESTAMPTZ,

    CONSTRAINT fk_payment_subscription_outbox_payment FOREIGN KEY (payment_id)
        REFERENCES payments(payment_id) ON DELETE CASCADE,

    CONSTRAINT fk_payment_subscription_outbox_subscription FOREIGN KEY (subscription_id)
        REFERENCES user_subscriptions(subscription_id) ON DELETE SET NULL,

    CONSTRAINT chk_payment_subscription_outbox_event
        CHECK (event IN ('succeeded', 'failed'))
);

CREATE INDEX idx_payment_subscription_outbox_unprocessed
    ON payment_subscription_outbox (processed_at)
    WHERE processed_at IS NULL;

CREATE INDEX idx_payment_subscription_outbox_retry
    ON payment_subscription_outbox (retry_count, last_retry_at)
    WHERE processed_at IS NULL;

CREATE UNIQUE INDEX uniq_payment_subscription_outbox_event
    ON payment_subscription_outbox (payment_id, event);

CREATE TABLE payment_referral_outbox (
    outbox_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    payment_id BIGINT NOT NULL,
    referrer_id BIGINT NOT NULL,
    referred_user_id BIGINT NOT NULL,

    payment_amount_usd NUMERIC(12,2) NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at TIMESTAMPTZ,

    CONSTRAINT fk_payment_referral_outbox_payment FOREIGN KEY (payment_id)
        REFERENCES payments(payment_id) ON DELETE CASCADE,
    CONSTRAINT fk_payment_referral_outbox_referrer FOREIGN KEY (referrer_id)
        REFERENCES users(user_id) ON DELETE CASCADE,
    CONSTRAINT fk_payment_referral_outbox_referred FOREIGN KEY (referred_user_id)
        REFERENCES users(user_id) ON DELETE CASCADE,

    CONSTRAINT chk_payment_referral_outbox_amount
        CHECK (payment_amount_usd >= 0)
);

CREATE INDEX idx_payment_referral_outbox_unprocessed
    ON payment_referral_outbox (processed_at)
    WHERE processed_at IS NULL;

CREATE UNIQUE INDEX uniq_payment_referral_outbox_payment
    ON payment_referral_outbox (payment_id);
