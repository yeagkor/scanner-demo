package main

import (
	"github.com/yeagkor/scanner-demo/auth/config"
	"github.com/yeagkor/scanner-demo/auth/internal/app"
)

func main() {
	cfg := config.MustLoad()

	app.Run(cfg)
}
