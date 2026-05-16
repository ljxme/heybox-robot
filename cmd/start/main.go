package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"heybox-robot/internal/ai"
	"heybox-robot/internal/config"
	"heybox-robot/internal/database"
	"heybox-robot/internal/heybox"
	"heybox-robot/internal/logger"
	"heybox-robot/internal/bot"

	"go.uber.org/zap"
)

func main() {
	cfgPath := flag.String("config", "config.json", "path to config file")
	flag.Parse()

	// Init logger
	logger.Init("./log")
	defer logger.Sync()

	// Load config
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Create heybox client
	client := heybox.NewClient(&cfg.Heybox)

	// Load saved authentication
	if err := client.LoadCookie("./cookie.json"); err != nil {
		logger.L.Fatal("[START] no cookie found — run 'login' command first")
	}

	// Init database
	db, err := database.NewSQLite(cfg.Database.Path)
	if err != nil {
		logger.L.Fatal("[START] database init failed", zap.Error(err))
	}
	defer db.Close()

	// Init AI client
	aiClient := ai.NewClient(&cfg.AI)

	// Create orchestrator
	orch := bot.NewOrchestrator(cfg, client, aiClient, db)

	// Set up signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		logger.L.Info("[START] received signal", zap.String("signal", sig.String()))
		cancel()
	}()

	logger.L.Info("[START] bot starting",
		zap.String("config", *cfgPath),
		zap.Bool("auto_comment", cfg.AutoComment.Enabled),
	)

	if err := orch.Start(ctx); err != nil {
		logger.L.Fatal("[START] bot error", zap.Error(err))
	}

	logger.L.Info("[START] bot exited cleanly")
}
