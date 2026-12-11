package main

import (
	"github.com/yeagkor/scanner-demo/referral/config"
	"github.com/yeagkor/scanner-demo/referral/internal/app"
)

func main() {
	cfg := config.MustLoad()

	app.Run(cfg)
}
