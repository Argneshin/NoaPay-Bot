# 🤖 NoaPay Payment Bot in Go

Telegram storefront bot with NoaPay card-to-card payment gateway. Single-file Go, dual-mode runtime, SQLite, webhook signature verification, receipt upload, auto-reconcile.

[![AGPL-3.0](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](https://www.gnu.org/licenses/agpl-3.0.txt)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Telegram](https://img.shields.io/badge/Telegram-@Argneshin-26A5E4?logo=telegram&logoColor=white)](https://t.me/Argneshin)
[![Contact](https://img.shields.io/badge/Contact-@DevParsi-26A5E4?logo=telegram&logoColor=white)](https://t.me/DevParsi)

## 🚀 Quick Start

[![Quick Start](https://img.shields.io/badge/🚀_Quick_Start-Install-2ea44f?style=for-the-badge)](#-install)
[![Polling Mode](https://img.shields.io/badge/🔁_Polling-Run-blue?style=for-the-badge)](#-polling-mode)
[![Webhook Mode](https://img.shields.io/badge/🌐_Webhook-Run-purple?style=for-the-badge)](#-webhook-mode)
[![Telegram Channel](https://img.shields.io/badge/📢_Channel-@Argneshin-26A5E4?style=for-the-badge&logo=telegram&logoColor=white)](https://t.me/Argneshin)
[![Support](https://img.shields.io/badge/💬_Support-@DevParsi-26A5E4?style=for-the-badge&logo=telegram&logoColor=white)](https://t.me/DevParsi)
[![NoaPay Docs](https://img.shields.io/badge/📚_Docs-NoaPay-orange?style=for-the-badge)](https://noapay.org/docs)

## ✨ Features

- 🧩 Single file (`main.go`) — no framework, no extra packaging
- 🔁 Dual run mode: `BOT_MODE=polling` or `BOT_MODE=webhook`
- 🔐 Request signing v2: HMAC-SHA256 + Timestamp + Nonce
- 🛡️ NoaPay webhook verification via `X-Starbot-Signature-V2`, 300s window, constant-time compare
- ♻️ Idempotency on invoice creation + dedup via `X-Starbot-Delivery`
- 📸 Receipt upload from Telegram to NoaPay
- ⏱️ Auto-reconcile every 10 minutes
- 💾 SQLite (pure Go, no CGO)
- 🌐 HTTP routes: `/tg/webhook`, `/noapay/webhook`, `/healthz`
- 🔄 Retry with backoff for 429/5xx
- 🇮🇷 Persian messages and status labels
- 🔢 Money math with `int64` (Toman)

## 📦 Requirements

- Go 1.21+
- Reachability to `api.telegram.org` and `noapay.org`
- Webhook mode only: public domain with valid HTTPS
- Telegram bot from BotFather
- Approved NoaPay API key + Webhook Secret

## 🚀 Install

```bash
mkdir noapaybot && cd noapaybot
# place main.go here
go mod init noapaybot
go get github.com/mymmrac/telego
go get modernc.org/sqlite
go build -o bot .
```

.env:

```env
TELEGRAM_BOT_TOKEN=123456789:AAAaaaBBBbbbCCCcccDDDddd
NOAPAY_API_KEY=a1b2c3d4e5f6...  # 64 hex
NOAPAY_WEBHOOK_SECRET=whsec_xxxxxxxxxxxxxxxxxxxxxxxxxxxx

BOT_MODE=polling
NOAPAY_BASE_URL=https://noapay.org
UNIT_PRICE_TOMAN=1000
PRODUCT_NAME=Premium Subscription
DB_PATH=bot.db
```

Run:

```bash
set -a; source .env; set +a
./bot
```

⚙️ Environment Variables

Name Required Default Description
TELEGRAM_BOT_TOKEN ✅ — Token from BotFather
NOAPAY_API_KEY ✅ — 64-char key
NOAPAY_WEBHOOK_SECRET ✅ — For signing and webhook verify
BOT_MODE — polling polling or webhook
WEBHOOK_PUBLIC_URL webhook — e.g. https://bot.example.com
WEBHOOK_LISTEN_ADDR — :8080 HTTP listen address
NOAPAY_BASE_URL — https://noapay.org Gateway base
NOAPAY_CALLBACK_URL — <public>/noapay/webhook Webhook URL
DB_PATH — bot.db SQLite path
UNIT_PRICE_TOMAN — 1000 Unit price
PRODUCT_NAME — Subscription Product name

🔁 Polling Mode

```bash
BOT_MODE=polling \
TELEGRAM_BOT_TOKEN=... NOAPAY_API_KEY=... NOAPAY_WEBHOOK_SECRET=... \
./bot
```

NoaPay webhooks still require a public HTTPS URL (e.g. Cloudflare Tunnel to :8080).

🌐 Webhook Mode

```bash
BOT_MODE=webhook WEBHOOK_PUBLIC_URL=https://bot.example.com \
TELEGRAM_BOT_TOKEN=... NOAPAY_API_KEY=... NOAPAY_WEBHOOK_SECRET=... \
./bot
```

Route Method Purpose
/tg/webhook POST Telegram updates
/noapay/webhook POST NoaPay events
/healthz GET Health check

🛠️ NoaPay Dashboard Setup

1. Sign in at noapay.org/login
2. API Keys → new key
3. Store API Key and Webhook Secret in env
4. Set Return host = bot domain
5. Set Webhook URL = https://<domain>/noapay/webhook
6. Wait for admin approval
7. Enable Custom Gateway (required for v2)

Verify: curl https://noapay.org/api/v2 -H "X-API-Key: <KEY>" → enabled: true.

🤖 BotFather Setup

```
/setcommands
start - Start
order - Buy
status - Order status
help - Help
```

🔄 Flow

```
/start → select quantity → POST /api/v2/invoices
     → show card + exact total_toman + hosted payment link
     → user transfers + sends receipt photo
     → POST /api/v2/invoices/{id}/receipt
     → NoaPay webhook → confirmed/completed = paid
     → final message to user
```

Supported webhooks:

Event Result
order.receipt_sent Under review
invoice.confirmed ✅ Paid
invoice.completed ✅ Paid
invoice.rejected ❌ Rejected
invoice.expired ⏰ Expired
invoice.cancelled 🚫 Cancelled
order.partial_payment 💸 Partial

📊 Statuses

Status Meaning Final
created Awaiting invoice creation No
awaiting_payment Awaiting payment No
under_review Receipt under review No
paid Payment verified Yes
rejected Rejected Yes
expired Expired Yes
cancelled Cancelled Yes
partial_payment Partial payment No

status:"paid" in v1 means "under review"; in v2 it means "paid". This bot uses v2.

🔒 Security

Request signing v2

```
canonical = timestamp + "\n" + nonce + "\n" + METHOD + "\n"
          + "/api/v2" + path + "\n" + sha256_hex(raw_body)
signature = HMAC-SHA256(secret, canonical)
header    = X-Starbot-Request-Signature: v1=<hex>
```

· Timestamp within ±300s
· Unique nonce (16-byte hex)
· secret = NOAPAY_WEBHOOK_SECRET, no hex-decode

NoaPay webhook verification

```
X-Starbot-Signature-V2: t=<unix>,v1=<hex>
signed   = "<t>.<rawBody>"
expected = HMAC-SHA256(secret, signed)
accept if |now - t| ≤ 300s and constant-time match
```

· Raw bytes, never re-serialized JSON
· Mismatch → 401
· Dedupe by X-Starbot-Delivery

Never do this

❌ Wrong ✅ Correct
Verify over JSON.stringify(body) Use raw bytes
Hex-decode the secret Use UTF-8 string as-is
Use API Key as HMAC key Use Webhook Secret
Mark paid on return_url Only on confirmed/completed webhook
Show amount to user Show total_toman
Floats for money int64 Toman
Send Rial in amount Always Toman
API Key in client Server env only
http:// or localhost webhook Public https:// only
Slow webhook (>4s) Reply 200 fast, work in goroutine

Telegram webhook secret

· Random SecretToken generated at startup (24-byte hex)
· Verified via X-Telegram-Bot-Api-Secret-Token on every request
· Mismatch → 403

💾 Database

SQLite with WAL and busy_timeout.

orders

Column Type Notes
id INTEGER PK Internal id
user_tg_id INTEGER Buyer Telegram id
quantity INTEGER Unit count
amount_toman INTEGER Base amount
total_toman INTEGER Amount to pay (incl. offset/fee)
invoice_id TEXT UNIQUE NoaPay v2 id
external_ref TEXT UNIQUE Internal ref (tg-<user>-<ns>)
status TEXT Internal status
reason TEXT Reject/cancel reason
created_at / updated_at INTEGER Unix seconds

deliveries

Column Type Notes
delivery_id TEXT PK X-Starbot-Delivery
received_at INTEGER Receipt time

idem_keys

Reserved for optional idempotency (unused by default).

🧪 Webhook Signature Test

```go
func TestVerifyNoaPayWebhook(t *testing.T) {
    secret := "noapay_test_secret_do_not_use"
    ts := int64(1767225600)
    body := []byte(`{"event":"invoice.confirmed","invoice_token":"abc123","order_code":"ORD1","status":"confirmed","quantity":1,"stars_count":1,"total_toman":"100007.00","metadata":"order-1001","timestamp":"2026-01-01T00:00:00.000Z"}`)
    header := "t=1767225600,v1=486e7c661484f3cc0fda57067cf52684114e62fdafc10bcdcc4612da445ceb35"

    if !VerifyNoaPayWebhook(body, header, secret, ts) {
        t.Fatal("valid signature rejected")
    }
    if VerifyNoaPayWebhook(append(body, ' '), header, secret, ts) {
        t.Fatal("tampered body accepted")
    }
    if VerifyNoaPayWebhook(body, header, secret, ts+400) {
        t.Fatal("stale timestamp accepted")
    }
}
```

```bash
go test -v -run TestVerifyNoaPayWebhook
```

⚠️ Common NoaPay Errors

error_code HTTP Fix
INVALID_API_KEY 401 Wrong header or key
API_KEY_DISABLED 401 Key disabled
API_KEY_PENDING_APPROVAL 403 Wait for approval
CUSTOM_GATEWAY_DISABLED 403 Custom gateway not enabled
PLATFORM_CARD_NOT_ALLOWED 403 Key locked to own-card
INVALID_AMOUNT 400 Not a multiple of unit price
OPEN_INVOICE_EXISTS 409 Existing open invoice
IDEMPOTENCY_CONFLICT 409 Same key, different body
RATE_LIMIT_EXCEEDED 429 Backoff and retry
NO_CARDS_AVAILABLE 503 No receiving card
NO_OWNER_CARDS / OWNER_CARDS_PENDING 503 Add approved card
BOT_OFFLINE 503 Outside working hours
INVOICE_EXPIRED 410 Invoice expired
FILE_TOO_LARGE 413 Receipt >10MB
SIGNATURE_REQUIRED / INVALID_SIGNATURE 401 Wrong request signature
NONCE_REPLAYED 401 Nonce reused

The bot maps these to user-facing Persian messages automatically.

📈 Monitoring

Logs on stdout:

```
2026-12-03 12:34:56.789012 telegram webhook set to https://bot.example.com/tg/webhook
2026-12-03 12:34:58.123456 HTTP listening on :8080
2026-12-03 12:35:10.456789 webhook for unknown invoice "3f9c..."
2026-12-03 12:35:12.789012 reconcile get 3f9c...: noapay 503 ...
```

Health

```bash
curl -sf http://localhost:8080/healthz && echo OK
```

Order counts

```bash
sqlite3 bot.db "SELECT status, COUNT(*) FROM orders GROUP BY status;"
```

Recent orders

```bash
sqlite3 bot.db "SELECT external_ref, total_toman, status, datetime(created_at,'unixepoch') \
                FROM orders ORDER BY id DESC LIMIT 20;"
```

🐧 systemd

/etc/systemd/system/noapaybot.service:

```ini
[Unit]
Description=NoaPay Telegram Bot
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=noapay
Group=noapay
WorkingDirectory=/opt/noapaybot
EnvironmentFile=/opt/noapaybot/.env
ExecStart=/opt/noapaybot/bot
Restart=on-failure
RestartSec=5
StandardOutput=journal
StandardError=journal
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/noapaybot
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

```bash
sudo useradd -r -s /usr/sbin/nologin noapay
sudo mkdir -p /opt/noapaybot && sudo chown noapay:noapay /opt/noapaybot
# copy bot + .env to /opt/noapaybot
sudo systemctl daemon-reload
sudo systemctl enable --now noapaybot
sudo journalctl -u noapaybot -f
```

Nginx reverse proxy

```nginx
server {
    listen 443 ssl http2;
    server_name bot.example.com;

    ssl_certificate     /etc/letsencrypt/live/bot.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/bot.example.com/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host              $host;
        proxy_set_header X-Real-IP         $remote_addr;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 30s;
    }
}
```

🐳 Docker

Dockerfile:

```dockerfile
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/bot .

FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=build /out/bot /app/bot
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/bot"]
```

docker-compose.yml:

```yaml
services:
  noapaybot:
    build: .
    restart: unless-stopped
    env_file: .env
    ports:
      - "8080:8080"
    volumes:
      - ./data:/app/data
    environment:
      DB_PATH: /app/data/bot.db
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://127.0.0.1:8080/healthz"]
      interval: 30s
      timeout: 5s
      retries: 3
```

```bash
docker compose up -d --build
docker compose logs -f
```

💾 Backup & Restore

WAL-safe backup

```bash
sqlite3 bot.db ".backup '/backup/bot-$(date +%F).db'"
```

Daily cron

```cron
0 3 * * * sqlite3 /opt/noapaybot/bot.db ".backup '/backup/bot-$(date +\%F).db'" && find /backup -name 'bot-*.db' -mtime +30 -delete
```

Restore

```bash
sudo systemctl stop noapaybot
cp /backup/bot-2026-12-03.db /opt/noapaybot/bot.db
sudo chown noapay:noapay /opt/noapaybot/bot.db
sudo systemctl start noapaybot
```

🧭 Extending

· 🎟️ Discount codes
· 📦 Fixed plans (1-month, 3-month)
· 👥 Admin panel (/admin) for order view
· 🔔 Admin notification on successful payment
· 📊 Daily sales report to admin channel
· 🔁 Auto-cancel expired invoices
· 🎁 Referral codes via customer_ref/metadata
· 🌍 i18n
· 🧪 Integration tests with httptest

Adding card_source: "own"

If the key returns PLATFORM_CARD_NOT_ALLOWED:

```go
reqBody["card_source"] = "own"
```

Ensure own_card_allowed: true in GET /api/v2.

Change card

```go
func (n *NoaPay) ChangeCard(ctx context.Context, id string) (*V2Invoice, error) {
    _, err := n.call(ctx, http.MethodPost, "/invoices/"+id+"/change-card", []byte("{}"), "")
    if err != nil { return nil, err }
    return n.GetInvoice(ctx, id)
}
```

🆘 Troubleshooting

Issue Cause Fix
Bot silent Wrong token or webhook not set curl https://api.telegram.org/bot<TOKEN>/getMe
401 invalid signature in logs Wrong secret or modified body Check NOAPAY_WEBHOOK_SECRET (no hex-decode)
403 CUSTOM_GATEWAY_DISABLED Custom gateway not enabled Ask NoaPay to enable
400 INVALID_AMOUNT Wrong unit price Match UNIT_PRICE_TOMAN to error message
User gets "invoice not found" Expired/cancelled invoice /order again
No NoaPay webhook http:// or localhost URL Public https:// only
NONCE_REPLAYED Server clock drift Enable chrony/ntpdate
Frequent RATE_LIMIT_EXCEEDED High invoice volume 20/min limit; queue or wait

🔗 Links

https://t.me/Argneshin
https://t.me/DevParsi
https://noapay.org/docs

· 📚 NoaPay docs: noapay.org/docs
· 📢 NoaPay channel: @noapay
· 🐹 Telego: github.com/mymmrac/telego
· 📱 BotFather: @BotFather
· 🗄️ SQLite Go: modernc.org/sqlite

📄 License

AGPL-3.0 — LICENSE

---

<div align="center">

𝐂𝐨𝐩𝐲𝐫𝐢𝐠𝐡𝐭 © 𝐀𝐫𝐠𝐧𝐞𝐬𝐡𝐢𝐧 · 𝐌𝐚𝐝𝐞 𝐰𝐢𝐭𝐡 𝐂𝐨𝐟𝐟𝐞𝐞 & 𝐂𝐨𝐝𝐞𝐝 𝐛𝐲 𝐃𝐞𝐯𝐏𝐚𝐫𝐬𝐢

Channel · Support

</div>
