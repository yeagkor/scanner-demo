ALTER TABLE pending_registrations ADD COLUMN IF NOT EXISTS referral_token TEXT;

CREATE TABLE IF NOT EXISTS referral_claim_outbox (
    outbox_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL,
    referral_token TEXT NOT NULL,

    retry_count BIGINT NOT NULL DEFAULT 0,
    last_error TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_retry_at TIMESTAMPTZ,
    processed_at TIMESTAMPTZ,

    CONSTRAINT fk_referral_claim_outbox_user FOREIGN KEY (user_id)
       REFERENCES users(user_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_referral_claim_outbox_unprocessed
    ON referral_claim_outbox (processed_at, created_at ASC)
    WHERE processed_at IS NULL;

CREATE TABLE IF NOT EXISTS referral_referee_benefits (
    benefit_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    referrer_id BIGINT NOT NULL,
    created_by BIGINT NOT NULL,
    updated_by BIGINT NOT NULL,

    discount_percent INT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_referral_referee_benefits_referrer FOREIGN KEY (referrer_id)
        REFERENCES referral_profiles(referrer_id) ON DELETE CASCADE,
    CONSTRAINT fk_referral_referee_benefits_created_by FOREIGN KEY (created_by)
        REFERENCES users(user_id) ON DELETE RESTRICT,
    CONSTRAINT fk_referral_referee_benefits_updated_by FOREIGN KEY (updated_by)
        REFERENCES users(user_id) ON DELETE RESTRICT,

    CONSTRAINT chk_referral_referee_benefits_discount_percent
        CHECK (discount_percent > 0 AND discount_percent <= 100),

    CONSTRAINT uq_referral_referee_benefits_referrer UNIQUE (referrer_id)
);

CREATE INDEX IF NOT EXISTS idx_referral_referee_benefits_referrer_id
    ON referral_referee_benefits (referrer_id);

CREATE TABLE IF NOT EXISTS referral_referee_claims (
    claim_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    referred_user_id BIGINT NOT NULL,
    referrer_id BIGINT NOT NULL,
    consumed_payment_id BIGINT,

    referral_token VARCHAR(32) NOT NULL,

    discount_percent INT NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'allocated',

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    consumed_at TIMESTAMPTZ,

    CONSTRAINT fk_referral_referee_claims_referred FOREIGN KEY (referred_user_id)
        REFERENCES users(user_id) ON DELETE RESTRICT,
    CONSTRAINT fk_referral_referee_claims_referrer FOREIGN KEY (referrer_id)
        REFERENCES referral_profiles(referrer_id) ON DELETE RESTRICT,
    CONSTRAINT fk_referral_referee_claims_payment FOREIGN KEY (consumed_payment_id)
        REFERENCES payments(payment_id) ON DELETE RESTRICT,

    CONSTRAINT chk_referral_referee_claims_discount_percent
        CHECK (discount_percent > 0 AND discount_percent <= 100),
    CONSTRAINT chk_referral_referee_claims_status
        CHECK (status IN ('allocated', 'consumed')),
    CONSTRAINT chk_referral_referee_claims_consumed
        CHECK (
            (status = 'consumed' AND consumed_payment_id IS NOT NULL
                AND consumed_at IS NOT NULL)
            OR (status <> 'consumed')
        ),

    CONSTRAINT uq_referral_referee_claims_referred_user UNIQUE (referred_user_id),
    CONSTRAINT uq_referral_referee_claims_consumed_payment UNIQUE (consumed_payment_id)
);

CREATE INDEX IF NOT EXISTS idx_referral_referee_claims_referrer_created
    ON referral_referee_claims (referrer_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_referral_referee_claims_referred_status
    ON referral_referee_claims (referred_user_id, status);

CREATE UNIQUE INDEX IF NOT EXISTS uq_referral_referee_claims_one_open_per_user
    ON referral_referee_claims (referred_user_id)
    WHERE status IN ('allocated');
