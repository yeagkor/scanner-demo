CREATE TABLE referral_profiles (
    referrer_id BIGINT PRIMARY KEY,

    referral_token VARCHAR(32) NOT NULL,

    status VARCHAR(16) NOT NULL DEFAULT 'active',

    available_usd NUMERIC(12, 2) NOT NULL DEFAULT 0,
    total_earned_usd NUMERIC(12, 2) NOT NULL DEFAULT 0,
    total_withdrawn_usd NUMERIC(12, 2) NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_referral_profiles_referrer FOREIGN KEY (referrer_id)
       REFERENCES users(user_id) ON DELETE CASCADE,

    CONSTRAINT chk_referral_profiles_status CHECK (
       status IN ('active', 'suspended', 'closed')),
    CONSTRAINT chk_referral_profiles_non_negative CHECK (
       total_earned_usd >= 0 AND available_usd >= 0
           AND total_withdrawn_usd >= 0),

    CONSTRAINT uq_referral_profiles_token UNIQUE (referral_token)
);

CREATE INDEX idx_referral_profiles_token
    ON referral_profiles (referral_token);


CREATE TABLE referral_earnings (
    earning_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    referrer_id BIGINT NOT NULL,
    referred_user_id BIGINT NOT NULL,
    payment_id BIGINT NOT NULL,

    payment_amount_usd NUMERIC(12, 2) NOT NULL,
    percent INT NOT NULL,
    amount_usd NUMERIC(12, 2) NOT NULL,
    balance_applied BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    available_at TIMESTAMPTZ NOT NULL,

    reversed BOOLEAN NOT NULL DEFAULT FALSE,
    reversed_at TIMESTAMPTZ,

    CONSTRAINT fk_referral_earnings_referrer FOREIGN KEY (referrer_id)
        REFERENCES referral_profiles(referrer_id) ON DELETE RESTRICT ,
    CONSTRAINT fk_referral_earnings_referred FOREIGN KEY (referred_user_id)
        REFERENCES users(user_id) ON DELETE RESTRICT,
    CONSTRAINT fk_referral_earnings_payment FOREIGN KEY (payment_id)
        REFERENCES payments(payment_id) ON DELETE RESTRICT,

    CONSTRAINT chk_referral_earnings_payment_amount CHECK (payment_amount_usd >= 0),
    CONSTRAINT chk_referral_earnings_amount CHECK (amount_usd >= 0),
    CONSTRAINT chk_referral_earnings_percent CHECK (percent > 0 AND percent <= 100),

    CONSTRAINT uq_referral_earnings_payment UNIQUE (payment_id)
);

CREATE INDEX idx_referral_earnings_referrer_created
    ON referral_earnings (referrer_id, created_at DESC);
CREATE INDEX idx_referral_earnings_referrer_available
    ON referral_earnings (referrer_id, available_at)
    WHERE reversed = FALSE;
CREATE INDEX idx_referral_earnings_available_at
    ON referral_earnings (available_at)
    WHERE reversed = FALSE;

CREATE TABLE referral_withdrawals (
    withdrawal_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    referrer_id BIGINT NOT NULL,
    processed_by BIGINT,

    amount_usd NUMERIC(12, 2) NOT NULL,

    status VARCHAR(32) NOT NULL DEFAULT 'created',
    method VARCHAR(32),

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    cancellation_reason TEXT,

    CONSTRAINT fk_referral_withdrawals_referrer FOREIGN KEY (referrer_id)
        REFERENCES referral_profiles(referrer_id) ON DELETE RESTRICT,
    CONSTRAINT fk_referral_withdrawals_processed FOREIGN KEY (processed_by)
        REFERENCES users(user_id) ON DELETE RESTRICT,

    CONSTRAINT chk_referral_withdrawals_amount CHECK (amount_usd > 0),
    CONSTRAINT chk_referral_withdrawals_method CHECK (
        method IN ('crypto')
        ),
    CONSTRAINT chk_referral_withdrawals_status CHECK (
      status IN ('created', 'processing', 'completed', 'cancelled')
      )
);

CREATE UNIQUE INDEX idx_unique_active_withdrawal_per_user
    ON referral_withdrawals (referrer_id)
    WHERE status IN ('created', 'processing');

CREATE INDEX idx_referral_withdrawals_referrer_id
    ON referral_withdrawals(referrer_id);

CREATE INDEX idx_referral_withdrawals_status_created
    ON referral_withdrawals(status, created_at);

CREATE TABLE referral_crypto_withdrawals (
    withdrawal_id BIGINT PRIMARY KEY,

    crypto_currency VARCHAR(16) NOT NULL,
    crypto_network VARCHAR(16) NOT NULL,
    to_address VARCHAR(256) NOT NULL,

    amount_crypto NUMERIC(24,8),
    fee_crypto NUMERIC(24,8),

    CONSTRAINT fk_referral_crypto_withdrawal FOREIGN KEY (withdrawal_id)
        REFERENCES referral_withdrawals(withdrawal_id) ON DELETE CASCADE,

    CONSTRAINT chk_crypto_withdrawal_amount_crypto CHECK (amount_crypto >= 0),
    CONSTRAINT chk_crypto_withdrawal_fee_crypto CHECK (fee_crypto >= 0)
);
