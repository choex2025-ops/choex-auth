package main

import (
	"github.com/choex2025-ops/choex-auth/internal/config"
	"github.com/choex2025-ops/choex-auth/internal/database"
	"github.com/choex2025-ops/choex-auth/internal/server"
)

func main() {
	cfg := config.Load()
	database.Init(cfg)
	server.Run(cfg)
}
