package main

import (
	"log"
	"net/http"

	"workbench/server/internal/config"
	"workbench/server/internal/database"
	"workbench/server/route"
	applog "workbench/server/util/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := database.Init(cfg.MySQL.DSN); err != nil {
		applog.Warn("database not ready at startup", "err", err)
		// Allow /health without DB for shell probe; later handlers will fail clearly.
	}

	r := route.InitRouter()
	addr := config.Addr()
	applog.Info("server starting", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("listen: %v", err)
	}
}
