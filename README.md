# heybox-robot

**AI-powered bot for Xiaoheihe (小黑盒) gaming community** — automatically replies to @-mentions and engages in hot-topic discussions.

> [**中文文档 → README-CN.md**](./README-CN.md)

Built upon [xhhRobot](https://github.com/SomeOvO/xhhRobot), this is a full refactor with proper Go project layout, clean architecture, and extended capabilities.

---

## Features

| Capability | Description |
|---|---|
| **@-Mention Auto-Reply** | When whitelisted users @ the bot, it fetches the post context and generates a relevant reply via AI |
| **Hot-Topic Auto-Comment** | Periodically browses trending posts and posts AI-generated comments that fit the discussion (the "watering" / engagement strategy) |

---

## Quick Start

### Prerequisites

- Go 1.21+
- A Xiaoheihe account
- An OpenAI-compatible API key (or any LLM with a compatible endpoint)

### 1. Get the code

```bash
git clone https://github.com/SomeOvO/SomeOvO/xhhRobot.git
# or use your own fork
```

### 2. Install dependencies

```bash
go mod tidy
```

### 3. Configure

```bash
cp config.example.json config.json
```

Edit `config.json` with your settings:

| Field | Description |
|---|---|
| `heybox.device_id` | Any 32-char hex string (e.g. `a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6`) |
| `ai.token` | Your OpenAI-compatible API key |
| `reply.owner_ids` | Your Xiaoheihe user ID(s) |
| `auto_comment.enabled` | Set `true` to enable hot-topic auto-commenting |

### 4. Login

```bash
go run . -mode login
```

Scan the QR code displayed in the terminal with the Xiaoheihe app.

### 5. Start the bot

```bash
go run . -mode start
```

---

## Project Structure

```
├── main.go                     # Entry: go run . -mode login | start | test
├── internal/
│   ├── config/                 # Config loading, validation, defaults
│   ├── logger/                 # Structured logging (zap, console + file)
│   ├── database/               # Database interface + SQLite implementation
│   ├── heybox/                 # Xiaoheihe API client (signing, auth, messaging, comments)
│   ├── ai/                     # AI client (OpenAI-compatible) + prompt templates
│   ├── bot/                    # Bot orchestration (@-reply engine + auto-comment engine)
│   └── models/                 # Shared data types
├── cmd/
│   ├── login/                  # Standalone login command
│   └── start/                  # Standalone start command
└── deploy/                     # Dockerfile, docker-compose.yml, systemd unit
```

---

## Configuration Reference

```json
{
  "heybox": {
    "device_id": "your-device-id",
    "base_url": "https://api.xiaoheihe.cn",
    "web_version": "1.0.2",
    "version": "1.0.0"
  },
  "database": {
    "type": "sqlite",
    "path": "./data/bot.db"
  },
  "ai": {
    "model": "gpt-4o-mini",
    "base_url": "https://api.openai.com/v1/chat/completions",
    "token": "sk-your-key",
    "reply_prompt": "You are an active Xiaoheihe gamer. Reply naturally to @-messages. Keep it short and fun. Topics: ?!top!? Tags: ?!tag!?",
    "post_prompt": "You are a game enthusiast. Generate an interesting comment for this forum post. First line = title, blank line, then body. 50-200 chars."
  },
  "reply": {
    "owner_ids": ["123456"],
    "check_interval": 30,
    "reply_interval": 10,
    "auto_mark_replied": false
  },
  "auto_comment": {
    "enabled": false,
    "interval_min_sec": 300,
    "interval_max_sec": 900,
    "max_daily_replies": 30,
    "reply_to_hot": true,
    "hot_post_interval_sec": 600
  }
}
```

---

## Build

```bash
go build -o heybox-robot .
go vet ./...
```

### Cross-compile

```bash
GOOS=linux GOARCH=amd64 go build -o heybox-robot-linux .
GOOS=windows GOARCH=amd64 go build -o heybox-robot.exe .
GOOS=darwin GOARCH=arm64 go build -o heybox-robot-macos .
```

---

## Deployment

### Docker

```bash
docker compose -f deploy/docker-compose.yml up -d
```

### systemd

```bash
sudo cp deploy/heybox-robot.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now heybox-robot
```

---

## Architecture Notes

- **Signing**: The Xiaoheihe API requires a custom `hkey`/`nonce` signature on every request. The algorithm (`internal/heybox/client.go`) is ported from the original xhhRobot — it uses MD5 mixing, byte confusion functions (`vm`/`qm`/`_m`/`ym`/`gm`), and an interleaved string construction.
- **Auth**: QR-code based login. Cookies are persisted to `cookie.json`.
- **Safety**: The bot respects daily reply limits and randomizes intervals between actions to avoid rate-limiting.

---

## Credits

- [xhhRobot](https://github.com/SomeOvO/xhhRobot) — Original project and Xiaoheihe API reversing
- [go-qrcode](https://github.com/skip2/go-qrcode) — QR code generation
- [zap](https://github.com/uber-go/zap) — Structured logging

---

## License

MIT
