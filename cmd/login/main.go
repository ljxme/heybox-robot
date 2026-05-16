package main

import (
	"flag"
	"fmt"
	"os"

	"heybox-robot/internal/config"
	"heybox-robot/internal/heybox"
	"heybox-robot/internal/logger"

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
		// If it's just "created template", that's informative, not fatal
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Create heybox client
	client := heybox.NewClient(&cfg.Heybox)

	// Try to load existing cookie
	if err := client.LoadCookie("./cookie.json"); err != nil {
		logger.L.Info("[LOGIN] no saved cookie found, starting fresh login")
	}

	// Perform login
	if err := client.Login("./cookie.json"); err != nil {
		logger.L.Fatal("[LOGIN] login failed", zap.Error(err))
	}

	fmt.Println("登录成功！Cookie 已保存到 ./cookie.json")
}
