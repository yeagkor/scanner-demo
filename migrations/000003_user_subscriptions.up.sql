-- user_subscriptions is created before payments; payment_id FK is added in migration 000005.
CREATE TABLE user_subscriptions (
    subscription_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,
    pricing_id BIGINT NOT NULL,

    payment_id BIGINT,
    granted_by BIGINT,
    updated_by BIGINT,

    status VARCHAR(32) NOT NULL,

    is_trial BOOLEAN NOT NULL DEFAULT FALSE,

    price_usd NUMERIC(10, 2) NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    cancelled_at TIMESTAMPTZ,

    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,

    cancellation_reason TEXT,

    CONSTRAINT fk_user_subscriptions_user FOREIGN KEY (user_id)
        REFERENCES users(user_id) ON DELETE RESTRICT,
    CONSTRAINT fk_user_subscriptions_pricing FOREIGN KEY (pricing_id)
        REFERENCES plan_pricing(pricing_id) ON DELETE RESTRICT,
    CONSTRAINT fk_user_subscriptions_granted_by FOREIGN KEY (granted_by)
        REFERENCES users(user_id) ON DELETE SET NULL,
    CONSTRAINT fk_user_subscriptions_updated_by FOREIGN KEY (updated_by)
        REFERENCES users(user_id) ON DELETE SET NULL,

    CONSTRAINT chk_user_subscriptions_status
        CHECK (status IN ('pending', 'payment_not_created',
                'waiting_for_payment', 'applied', 'upgraded', 'active',
                'cancelled', 'expired', 'payment_failed')),
    CONSTRAINT chk_user_subscriptions_price
        CHECK (price_usd >= 0),
    CONSTRAINT chk_user_subscriptions_dates
        CHECK (start_date IS NULL OR end_date IS NULL
                   OR start_date < end_date),
    CONSTRAINT chk_user_subscriptions_cancelled
        CHECK (status <> 'cancelled' OR cancelled_at IS NOT NULL)
);

CREATE INDEX idx_user_subscriptions_active_by_user
    ON user_subscriptions (user_id, start_date)
    WHERE status = 'active';

CREATE UNIQUE INDEX uq_user_one_pending_subscription
    ON user_subscriptions (user_id)
    WHERE status IN ('pending', 'waiting_for_payment');

CREATE UNIQUE INDEX uq_user_one_active_subscription
    ON user_subscriptions (user_id)
    WHERE status = 'active';

CREATE INDEX idx_user_subscriptions_pricing_id
    ON user_subscriptions (pricing_id);

CREATE INDEX idx_user_subscriptions_payment_id
    ON user_subscriptions (payment_id);

CREATE INDEX idx_user_subscriptions_user_created
    ON user_subscriptions (user_id, created_at DESC);

CREATE INDEX idx_user_subscriptions_user_status
    ON user_subscriptions (user_id, status);

CREATE TABLE subscription_event_outbox (
    outbox_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    subscription_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,

    event VARCHAR(16) NOT NULL,

    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,

    retry_count BIGINT NOT NULL DEFAULT 0,
    last_error TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_retry_at TIMESTAMPTZ,
    processed_at TIMESTAMPTZ,

    CONSTRAINT fk_subscription_event_outbox_subscription FOREIGN KEY (subscription_id)
        REFERENCES user_subscriptions(subscription_id) ON DELETE CASCADE,
    CONSTRAINT fk_subscription_event_outbox_user FOREIGN KEY (user_id)
        REFERENCES users(user_id) ON DELETE CASCADE,

    CONSTRAINT chk_subscription_event_outbox_event
        CHECK (event IN ('created', 'cancelled', 'expired', 'updated'))
);

CREATE INDEX idx_subscription_event_outbox_unprocessed
    ON subscription_event_outbox (processed_at, created_at ASC)
    WHERE processed_at IS NULL;
