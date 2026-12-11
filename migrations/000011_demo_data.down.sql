DROP TABLE demo_invoices;

DELETE FROM plan_pricing
WHERE plan_id IN (
    SELECT plan_id FROM subscription_plans WHERE name = 'Demo plan'
)
AND NOT EXISTS (
    SELECT 1 FROM user_subscriptions WHERE user_subscriptions.pricing_id = plan_pricing.pricing_id
);

DELETE FROM subscription_plans WHERE name = 'Demo plan'
AND NOT EXISTS (
    SELECT 1 FROM plan_pricing WHERE plan_pricing.plan_id = subscription_plans.plan_id
);
