CREATE TABLE subscription_plans (
    plan_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    created_by BIGINT,
    updated_by BIGINT,

    name VARCHAR(100) NOT NULL,
    description TEXT,

    tier INT NOT NULL,
    display_order INT NOT NULL,

    features JSONB NOT NULL DEFAULT '{}'::jsonb,
    limits   JSONB NOT NULL DEFAULT '{}'::jsonb,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_subscription_plans_created_by FOREIGN KEY (created_by)
        REFERENCES users(user_id) ON DELETE SET NULL,
    CONSTRAINT fk_subscription_plans_updated_by FOREIGN KEY (updated_by)
        REFERENCES users(user_id) ON DELETE SET NULL,

    CONSTRAINT chk_subscription_plans_tier CHECK (tier >= 0),
    CONSTRAINT chk_subscription_plans_display_order CHECK (display_order >= 0),

    CONSTRAINT uq_subscription_plans_name UNIQUE (name)
);

CREATE INDEX idx_subscription_plans_is_active
    ON subscription_plans (is_active);

CREATE INDEX idx_subscription_plans_tier
    ON subscription_plans (tier);

CREATE TABLE plan_pricing (
    pricing_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    plan_id BIGINT NOT NULL,

    created_by BIGINT,
    updated_by BIGINT,

    type VARCHAR(16) NOT NULL,

    duration_days INT NOT NULL,

    original_price_usd NUMERIC(10, 2) NOT NULL,
    price_usd NUMERIC(10, 2) NOT NULL,
    original_monthly_price_usd NUMERIC(10, 2),
    monthly_price_usd NUMERIC(10, 2),

    discount_percent INT,
    discount_amount_usd NUMERIC(10, 2),
    is_discounted BOOLEAN NOT NULL DEFAULT FALSE,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_plan_pricing_plan FOREIGN KEY (plan_id)
        REFERENCES subscription_plans(plan_id) ON DELETE RESTRICT,
    CONSTRAINT fk_plan_pricing_created_by FOREIGN KEY (created_by)
        REFERENCES users(user_id) ON DELETE SET NULL,
    CONSTRAINT fk_plan_pricing_updated_by FOREIGN KEY (updated_by)
        REFERENCES users(user_id) ON DELETE SET NULL,

    CONSTRAINT chk_plan_pricing_type
        CHECK (type IN ('regular', 'trial', 'promo')),
    CONSTRAINT chk_plan_pricing_duration_days
        CHECK (duration_days > 0),
    CONSTRAINT chk_plan_pricing_prices
        CHECK (original_price_usd >= 0 AND price_usd >= 0
                AND price_usd <= original_price_usd),
    CONSTRAINT chk_plan_pricing_discount_percent
        CHECK (discount_percent IS NULL
                OR (discount_percent >= 0 AND discount_percent <= 100)),
    CONSTRAINT chk_plan_pricing_discount_amount
        CHECK (discount_amount_usd IS NULL
                OR discount_amount_usd >= 0)
);

CREATE INDEX idx_plan_pricing_plan_id
    ON plan_pricing (plan_id);

CREATE INDEX idx_plan_pricing_plan_active
    ON plan_pricing (plan_id)
    WHERE is_active = TRUE;
