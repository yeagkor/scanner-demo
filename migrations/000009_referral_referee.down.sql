DROP TABLE IF EXISTS referral_referee_claims;
DROP TABLE IF EXISTS referral_referee_benefits;
DROP TABLE IF EXISTS referral_claim_outbox;

ALTER TABLE pending_registrations DROP COLUMN IF EXISTS referral_token;
