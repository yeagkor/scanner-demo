package main

import (
	"github.com/yeagkor/scanner-demo/subscription/config"
	"github.com/yeagkor/scanner-demo/subscription/internal/app"
)

func main() {
	cfg := config.MustLoad()

	app.Run(cfg)
}
