ALTER TABLE payments ADD COLUMN IF NOT EXISTS referral_discount_percent INT;

ALTER TABLE payments DROP CONSTRAINT IF EXISTS chk_payments_referral_discount_percent;
ALTER TABLE payments ADD CONSTRAINT chk_payments_referral_discount_percent
    CHECK (referral_discount_percent IS NULL OR (referral_discount_percent > 0 AND referral_discount_percent < 100));
