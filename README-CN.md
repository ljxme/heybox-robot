# heybox-robot

🤖 小黑盒 AI 自动回帖/回复机器人

> [**English version → README.md**](./README.md)

基于 [xhhRobot](https://github.com/SomeOvO/xhhRobot) 重构，采用标准 Go 项目布局，新增自动回帖功能。

---

## 功能

| 功能 | 说明 |
|------|------|
| **@消息自动回复** | 当白名单用户 @ 机器人时，AI 读取帖子内容后自动回复 |
| **热帖自动评论** | 定时浏览热门帖子，AI 根据帖子内容生成评论并回复 |

---

## 快速开始

### 环境要求

- Go 1.21+
- 一个小黑盒账号
- OpenAI 兼容 API 密钥

### 1. 获取代码

```bash
git clone <你的仓库地址>
cd heybox-robot
```

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 配置

```bash
cp config.example.json config.json
```

编辑 `config.json`：

| 字段 | 说明 |
|------|------|
| `heybox.device_id` | 任意32位十六进制字符串 |
| `ai.token` | OpenAI 兼容 API 密钥 |
| `reply.owner_ids` | 你的小黑盒用户 ID |
| `auto_comment.enabled` | 设为 `true` 启用自动回帖 |

### 4. 登录

```bash
go run . -mode login
```

用小黑盒 App 扫描终端显示的二维码。

### 5. 启动

```bash
go run . -mode start
```

---

## 项目结构

```
├── main.go                     # 入口: go run . -mode login | start | test
├── internal/
│   ├── config/                 # 配置加载、校验、默认值
│   ├── logger/                 # 结构化日志 (zap, 控制台+文件)
│   ├── database/               # 数据库接口 + SQLite 实现
│   ├── heybox/                 # 小黑盒 API 客户端（签名、认证、消息、评论）
│   ├── ai/                     # AI 客户端（OpenAI 兼容）+ Prompt 模板
│   ├── bot/                    # 机器人编排（@回复引擎 + 自动评论引擎）
│   └── models/                 # 共享数据类型
├── cmd/
│   ├── login/                  # 独立登录命令
│   └── start/                  # 独立启动命令
└── deploy/                     # Dockerfile、docker-compose、systemd 单元文件
```

---

## 配置参考

```json
{
  "heybox": {
    "device_id": "你的设备ID",
    "base_url": "https://api.xiaoheihe.cn"
  },
  "ai": {
    "model": "gpt-4o-mini",
    "token": "sk-你的密钥",
    "reply_prompt": "你是一个活跃的小黑盒用户，请自然回复 @消息。话题：?!top!? 标签：?!tag!?",
    "post_prompt": "生成一个有趣的游戏社区评论。第一行标题，空行后正文。50-200字。"
  },
  "reply": {
    "owner_ids": ["你的用户ID"],
    "check_interval": 30,
    "reply_interval": 10
  },
  "auto_comment": {
    "enabled": false,
    "interval_min_sec": 300,
    "interval_max_sec": 900,
    "max_daily_replies": 30,
    "reply_to_hot": true
  }
}
```

---

## 构建

```bash
go build -o heybox-robot.exe .
go vet ./...
```

### 交叉编译

```bash
GOOS=linux GOARCH=amd64 go build -o heybox-robot-linux .
GOOS=windows GOARCH=amd64 go build -o heybox-robot.exe .
GOOS=darwin GOARCH=arm64 go build -o heybox-robot-macos .
```

---

## 部署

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

## 技术要点

- **签名算法**: 小黑盒 API 要求在每次请求中携带 `hkey`/`nonce` 签名。算法位于 `internal/heybox/client.go`，包含 MD5 哈希、字节混淆函数（`vm`/`qm`/`_m`/`ym`/`gm`）和插值字符串构造。
- **登录认证**: 基于二维码扫码登录，Cookie 持久化到 `cookie.json`。
- **安全机制**: 机器人遵守每日回复上限，操作间隔随机化，避免触发风控。

---

## 致谢

- [xhhRobot](https://github.com/SomeOvO/xhhRobot) — 原始项目，提供小黑盒 API 逆向成果
- [go-qrcode](https://github.com/skip2/go-qrcode) — 二维码生成
- [zap](https://github.com/uber-go/zap) — 结构化日志

---

## 许可证

MIT
