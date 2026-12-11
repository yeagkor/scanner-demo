ALTER TABLE payments DROP CONSTRAINT IF EXISTS chk_payments_referral_discount_percent;
ALTER TABLE payments DROP COLUMN IF EXISTS referral_discount_percent;
