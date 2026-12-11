ALTER TABLE user_subscriptions
    ADD CONSTRAINT fk_user_subscriptions_payment
        FOREIGN KEY (payment_id) REFERENCES payments(payment_id) ON DELETE SET NULL;
