package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"heybox-robot/internal/ai"
	"heybox-robot/internal/bot"
	"heybox-robot/internal/config"
	"heybox-robot/internal/database"
	"heybox-robot/internal/heybox"
	"heybox-robot/internal/logger"

	"go.uber.org/zap"
)

func main() {
	cfgPath := flag.String("config", "config.json", "path to config file")
	mode := flag.String("mode", "start", "start | login | test")
	flag.Parse()

	logger.Init("./log")
	defer logger.Sync()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	client := heybox.NewClient(&cfg.Heybox)

	switch *mode {
	case "login":
		if err := client.Login("./cookie.json"); err != nil {
			logger.L.Fatal("[MAIN] login failed", zap.Error(err))
		}
		fmt.Println("登录成功！")

	case "start":
		if err := client.LoadCookie("./cookie.json"); err != nil {
			logger.L.Fatal("[MAIN] no cookie — run with -mode login first")
		}

		db, err := database.NewSQLite(cfg.Database.Path)
		if err != nil {
			logger.L.Fatal("[MAIN] db init failed", zap.Error(err))
		}
		defer db.Close()

		aiClient := ai.NewClient(&cfg.AI)
		orch := bot.NewOrchestrator(cfg, client, aiClient, db)

		// Simple signal handling
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			<-sigCh
			cancel()
		}()

		logger.L.Info("[MAIN] starting bot...")
		orch.Start(ctx)

	case "test":
		fmt.Println("heybox-robot v0.1.0 — 一切正常")

	default:
		fmt.Printf("未知模式: %s (可选: start | login | test)\n", *mode)
	}
}
