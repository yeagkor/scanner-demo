CREATE TABLE demo_invoices (
    invoice_id UUID PRIMARY KEY,
    amount NUMERIC(12,2) NOT NULL CHECK (amount >= 0),
    settles_at TIMESTAMPTZ NOT NULL,
    cancelled_at TIMESTAMPTZ
);

WITH plan AS (
    INSERT INTO subscription_plans (name, description, tier, display_order, limits)
    VALUES ('Demo plan', 'Local portfolio scenario', 1, 1, '{"max_sessions":3,"cu_limit":1000}')
    ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
    RETURNING plan_id
)
INSERT INTO plan_pricing (plan_id, type, duration_days, original_price_usd, price_usd,
                          original_monthly_price_usd, monthly_price_usd,
                          discount_percent, discount_amount_usd)
SELECT plan_id, 'regular', 30, 5.00, 5.00, 5.00, 5.00, 0, 0
FROM plan
WHERE NOT EXISTS (
    SELECT 1 FROM plan_pricing WHERE plan_pricing.plan_id = plan.plan_id
);
