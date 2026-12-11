package client

import (
	"context"
	"errors"
)

type DisabledGateway struct{}

func (DisabledGateway) OnTelegramUnlinked(context.Context, int64) error {
	return errors.New("Telegram integration is unavailable in the demo")
}
