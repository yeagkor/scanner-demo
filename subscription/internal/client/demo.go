package client

import (
	"context"
	"log/slog"
)

type DemoGateway struct{}

func (DemoGateway) OnUserSubscriptionChanged(context.Context, int64) error {
	return nil
}

func (DemoGateway) OnSubscriptionEvent(ctx context.Context, event *OnSubscriptionEventParam) error {
	slog.InfoContext(ctx, "demo subscription event", "id", event.SubscriptionId, "event", event.Event)
	return nil
}

type DemoArbitrage struct{}

func (DemoArbitrage) OnUserSubscriptionUpdate(context.Context, int64) error {
	return nil
}
