package main

import (
	"github.com/yeagkor/scanner-demo/payment/config"
	"github.com/yeagkor/scanner-demo/payment/internal/app"
)

func main() {
	cfg := config.MustLoad()

	app.Run(cfg)
}
