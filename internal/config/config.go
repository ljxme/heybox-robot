package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config is the top-level configuration structure.
type Config struct {
	Heybox   HeyboxConfig   `json:"heybox"`
	Database DatabaseConfig `json:"database"`
	AI          AIConfig          `json:"ai"`
	Reply       ReplyConfig       `json:"reply"`
	AutoComment AutoCommentConfig `json:"auto_comment"`
}

type HeyboxConfig struct {
	DeviceID   string `json:"device_id"`
	BaseURL    string `json:"base_url"`
	WebVersion string `json:"web_version"`
	Version    string `json:"version"`
}

type DatabaseConfig struct {
	Type   string `json:"type"` // "sqlite" or "postgres"
	Path   string `json:"path,omitempty"`
	Host   string `json:"host,omitempty"`
	Port   int    `json:"port,omitempty"`
	User   string `json:"user,omitempty"`
	Passwd string `json:"passwd,omitempty"`
	DBName string `json:"db_name,omitempty"`
}

type AIConfig struct {
	Model       string `json:"model"`
	BaseURL     string `json:"base_url"`
	Token       string `json:"token"`
	ReplyPrompt string `json:"reply_prompt"`
	PostPrompt  string `json:"post_prompt"`
}

type ReplyConfig struct {
	OwnerIDs       []string `json:"owner_ids"`
	CheckInterval  int      `json:"check_interval"`  // seconds
	ReplyInterval  int      `json:"reply_interval"`  // seconds
	AutoMarkReplied bool    `json:"auto_mark_replied"`
}

type AutoCommentConfig struct {
	Enabled           bool `json:"enabled"`
	IntervalMinSec    int  `json:"interval_min_sec"`
	IntervalMaxSec    int  `json:"interval_max_sec"`
	MaxDailyReplies   int  `json:"max_daily_replies"`
	ReplyToHotPosts   bool `json:"reply_to_hot"`
	HotPostIntervalSec int `json:"hot_post_interval_sec"`
}

// DefaultConfig returns a configuration with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Heybox: HeyboxConfig{
			BaseURL:    "https://api.xiaoheihe.cn",
			WebVersion: "1.0.2",
			Version:    "1.0.0",
		},
		Database: DatabaseConfig{
			Type: "sqlite",
			Path: "./data/bot.db",
		},
		AI: AIConfig{
			Model:       "gpt-4o-mini",
			BaseURL:     "https://api.openai.com/v1/chat/completions",
			ReplyPrompt: "你是一个活跃的小黑盒游戏社区用户，请以自然的口吻回复以下帖子中的@消息。保持简短有趣，不要提及你是AI。",
			PostPrompt:  "你是一个游戏爱好者，请生成一个有趣的小黑盒社区帖子，讨论游戏相关话题。长度在50-200字之间。",
		},
		Reply: ReplyConfig{
			CheckInterval:  30,
			ReplyInterval:  10,
			AutoMarkReplied: false,
		},
		AutoComment: AutoCommentConfig{
			Enabled:            false,
			IntervalMinSec:     300,
			IntervalMaxSec:     900,
			MaxDailyReplies:    30,
			ReplyToHotPosts:    true,
			HotPostIntervalSec: 600,
		},
	}
}

// Load reads config from a JSON file. If the file doesn't exist, it writes
// a default config template and returns an error asking the user to edit it.
func Load(path string) (*Config, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve config path: %w", err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Write default config as template
			cfg := DefaultConfig()
			tpl, _ := json.MarshalIndent(cfg, "", "  ")
			if writeErr := os.WriteFile(absPath, tpl, 0644); writeErr != nil {
				return nil, fmt.Errorf("write default config: %w", writeErr)
			}
			return nil, fmt.Errorf("config file not found, created template at %s — edit it and restart", absPath)
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Apply defaults for zero-values
	def := DefaultConfig()
	if cfg.Reply.CheckInterval == 0 {
		cfg.Reply.CheckInterval = def.Reply.CheckInterval
	}
	if cfg.Reply.ReplyInterval == 0 {
		cfg.Reply.ReplyInterval = def.Reply.ReplyInterval
	}
	if cfg.Heybox.BaseURL == "" {
		cfg.Heybox.BaseURL = def.Heybox.BaseURL
	}

	return &cfg, nil
}

// Validate checks the configuration for required fields.
func (c *Config) Validate() error {
	if c.Heybox.DeviceID == "" {
		return fmt.Errorf("heybox.device_id is required")
	}
	if c.AI.Token == "" {
		return fmt.Errorf("ai.token is required")
	}
	if len(c.Reply.OwnerIDs) == 0 {
		return fmt.Errorf("reply.owner_ids must have at least one owner ID")
	}
	if c.Database.Type != "sqlite" && c.Database.Type != "postgres" {
		return fmt.Errorf("database.type must be 'sqlite' or 'postgres', got %q", c.Database.Type)
	}
	return nil
}
