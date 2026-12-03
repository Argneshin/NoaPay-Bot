
# 🤖 ربات پرداخت NoaPay به زبان Go

ربات فروشگاهی تلگرام با درگاه پرداخت کارت‌به‌کارت NoaPay. تک‌فایل Go، دو حالت اجرا، SQLite، تأیید امضای وب‌هوک، آپلود رسید، ری‌کانسایل خودکار.

[![AGPL-3.0](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](https://www.gnu.org/licenses/agpl-3.0.txt)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Telegram](https://img.shields.io/badge/Telegram-@Argneshin-26A5E4?logo=telegram&logoColor=white)](https://t.me/Argneshin)
[![Contact](https://img.shields.io/badge/Contact-@DevParsi-26A5E4?logo=telegram&logoColor=white)](https://t.me/DevParsi)

## 🚀 شروع سریع

[![شروع سریع](https://img.shields.io/badge/🚀_شروع_سریع-Install-2ea44f?style=for-the-badge)](#-نصب)
[![حالت Polling](https://img.shields.io/badge/🔁_Polling-Run-blue?style=for-the-badge)](#-حالت-polling)
[![حالت Webhook](https://img.shields.io/badge/🌐_Webhook-Run-purple?style=for-the-badge)](#-حالت-webhook)
[![کانال تلگرام](https://img.shields.io/badge/📢_کانال-@Argneshin-26A5E4?style=for-the-badge&logo=telegram&logoColor=white)](https://t.me/Argneshin)
[![پشتیبانی](https://img.shields.io/badge/💬_پشتیبانی-@DevParsi-26A5E4?style=for-the-badge&logo=telegram&logoColor=white)](https://t.me/DevParsi)
[![مستندات NoaPay](https://img.shields.io/badge/📚_مستندات-NoaPay-orange?style=for-the-badge)](https://noapay.org/docs)

## ✨ ویژگی‌ها

- 🧩 تک‌فایل (`main.go`) — بدون فریمورک، بدون پکیج‌بندی اضافی
- 🔁 دو حالت اجرا: `BOT_MODE=polling` یا `BOT_MODE=webhook`
- 🔐 امضای درخواست v2: HMAC-SHA256 + Timestamp + Nonce
- 🛡️ تأیید وب‌هوک NoaPay با `X-Starbot-Signature-V2`، پنجرهٔ ۳۰۰ ثانیه، مقایسهٔ constant-time
- ♻️ Idempotency روی ساخت فاکتور و dedup با `X-Starbot-Delivery`
- 📸 آپلود رسید از تلگرام به NoaPay
- ⏱️ ری‌کانسایل خودکار هر ۱۰ دقیقه
- 💾 SQLite (pure Go، بدون CGO)
- 🌐 مسیرهای HTTP: `/tg/webhook`، `/noapay/webhook`، `/healthz`
- 🔄 Retry با backoff برای 429/5xx
- 🇮🇷 پیام‌ها و وضعیت‌ها به فارسی
- 🔢 محاسبات مالی با `int64` (تومان)

## 📦 پیش‌نیازها

- Go 1.21+
- دسترسی به `api.telegram.org` و `noapay.org`
- فقط برای حالت webhook: دامنهٔ عمومی با HTTPS معتبر
- ربات تلگرام از BotFather
- کلید API تأییدشده NoaPay + Webhook Secret

## 🚀 نصب

```bash
mkdir noapaybot && cd noapaybot
# main.go را اینجا بگذارید
go mod init noapaybot
go get github.com/mymmrac/telego
go get modernc.org/sqlite
go build -o bot .
```

فایل .env:

```env
TELEGRAM_BOT_TOKEN=123456789:AAAaaaBBBbbbCCCcccDDDddd
NOAPAY_API_KEY=a1b2c3d4e5f6...  # 64 hex
NOAPAY_WEBHOOK_SECRET=whsec_xxxxxxxxxxxxxxxxxxxxxxxxxxxx

BOT_MODE=polling
NOAPAY_BASE_URL=https://noapay.org
UNIT_PRICE_TOMAN=1000
PRODUCT_NAME=اشتراک ویژه
DB_PATH=bot.db
```

اجرا:

```bash
set -a; source .env; set +a
./bot
```

⚙️ متغیرهای محیطی

نام الزامی پیش‌فرض توضیح
TELEGRAM_BOT_TOKEN ✅ — توکن از BotFather
NOAPAY_API_KEY ✅ — کلید ۶۴ کاراکتری
NOAPAY_WEBHOOK_SECRET ✅ — هم برای امضا، هم تأیید وب‌هوک
BOT_MODE — polling polling یا webhook
WEBHOOK_PUBLIC_URL webhook — مثلاً https://bot.example.com
WEBHOOK_LISTEN_ADDR — :8080 آدرس شنود HTTP
NOAPAY_BASE_URL — https://noapay.org آدرس درگاه
NOAPAY_CALLBACK_URL — <public>/noapay/webhook آدرس وب‌هوک
DB_PATH — bot.db مسیر SQLite
UNIT_PRICE_TOMAN — 1000 قیمت هر واحد
PRODUCT_NAME — اشتراک نام محصول

🔁 حالت Polling

```bash
BOT_MODE=polling \
TELEGRAM_BOT_TOKEN=... NOAPAY_API_KEY=... NOAPAY_WEBHOOK_SECRET=... \
./bot
```

برای دریافت وب‌هوک NoaPay همچنان به یک URL عمومی HTTPS نیاز دارید (مثلاً Cloudflare Tunnel به پورت :8080).

🌐 حالت Webhook

```bash
BOT_MODE=webhook WEBHOOK_PUBLIC_URL=https://bot.example.com \
TELEGRAM_BOT_TOKEN=... NOAPAY_API_KEY=... NOAPAY_WEBHOOK_SECRET=... \
./bot
```

مسیر متد کاربرد
/tg/webhook POST آپدیت‌های تلگرام
/noapay/webhook POST رویدادهای NoaPay
/healthz GET بررسی سلامت

🛠️ پیکربندی NoaPay

1. ورود به noapay.org/login
2. API Keys → کلید جدید
3. ذخیرهٔ API Key و Webhook Secret در env
4. تنظیم Return host = دامنهٔ ربات
5. تنظیم Webhook URL = https://<domain>/noapay/webhook
6. تأیید کلید توسط پشتیبانی
7. فعال‌سازی Custom Gateway (لازم برای v2)

بررسی: curl https://noapay.org/api/v2 -H "X-API-Key: <KEY>" → باید enabled: true باشد.

🤖 پیکربندی BotFather

```
/setcommands
start - شروع
order - خرید
status - وضعیت سفارش‌ها
help - راهنما
```

🔄 جریان کار

```
/start → انتخاب تعداد → POST /api/v2/invoices
     → نمایش کارت + مبلغ دقیق (total_toman) + لینک پرداخت
     → کاربر واریز + ارسال عکس رسید
     → POST /api/v2/invoices/{id}/receipt
     → NoaPay webhook → confirmed/completed = پرداخت
     → پیام نهایی به کاربر
```

وب‌هوک‌های پشتیبانی‌شده:

رویداد نتیجه
order.receipt_sent در حال بررسی
invoice.confirmed ✅ پرداخت شد
invoice.completed ✅ پرداخت شد
invoice.rejected ❌ رد شد
invoice.expired ⏰ منقضی
invoice.cancelled 🚫 لغو
order.partial_payment 💸 پرداخت ناقص

📊 وضعیت‌ها

وضعیت معنی نهایی
created در انتظار ساخت فاکتور خیر
awaiting_payment منتظر پرداخت خیر
under_review رسید در بررسی خیر
paid پرداخت تأیید شد بله
rejected رد شد بله
expired منقضی بله
cancelled لغو بله
partial_payment پرداخت ناقص خیر

status:"paid" در API v1 یعنی «در حال بررسی»؛ در API v2 یعنی «پرداخت‌شده». این ربات از v2 استفاده می‌کند.

🔒 امنیت

امضای درخواست v2

```
canonical = timestamp + "\n" + nonce + "\n" + METHOD + "\n"
          + "/api/v2" + path + "\n" + sha256_hex(raw_body)
signature = HMAC-SHA256(secret, canonical)
header    = X-Starbot-Request-Signature: v1=<hex>
```

· timestamp در ±۳۰۰ ثانیه
· nonce یکتا (۱۶ بایت hex)
· secret = NOAPAY_WEBHOOK_SECRET بدون hex-decode

تأیید وب‌هوک NoaPay

```
X-Starbot-Signature-V2: t=<unix>,v1=<hex>
signed   = "<t>.<rawBody>"
expected = HMAC-SHA256(secret, signed)
accept if |now - t| ≤ 300s and constant-time match
```

· بدنهٔ خام (raw bytes)، هرگز JSON دوباره‌سریالایز شده
· عدم تطابق → 401
· Dedupe با X-Starbot-Delivery

کارهایی که هرگز نکنید

❌ اشتباه ✅ درست
تأیید امضا روی JSON.stringify(body) استفاده از raw bytes
hex-decode کردن سکرت استفاده از رشتهٔ UTF-8 به‌همان‌شکل
استفاده از API Key به‌عنوان HMAC key استفاده از Webhook Secret
علامت «پرداخت‌شده» در return_url فقط با وب‌هوک confirmed/completed
نمایش amount به کاربر نمایش total_toman
Float برای پول int64 تومان
ارسال Rial در amount همیشه تومان
API Key در کلاینت فقط env سمت سرور
وب‌هوک http:// یا localhost فقط https:// عمومی
پاسخ کندتر از ۴ ثانیه پاسخ ۲۰۰ سریع، کار در goroutine

امضای وب‌هوک تلگرام

· تولید SecretToken تصادفی هنگام اجرا (۲۴ بایت hex)
· بررسی هدر X-Telegram-Bot-Api-Secret-Token در هر درخواست
· ناسازگاری → 403

💾 دیتابیس

SQLite با WAL و busy_timeout.

orders

ستون نوع توضیح
id INTEGER PK شناسهٔ داخلی
user_tg_id INTEGER آیدی عددی خریدار
quantity INTEGER تعداد واحد
amount_toman INTEGER مبلغ اولیه
total_toman INTEGER مبلغ قابل پرداخت (شامل offset/fee)
invoice_id TEXT UNIQUE شناسهٔ NoaPay v2
external_ref TEXT UNIQUE شناسهٔ داخلی (tg-<user>-<ns>)
status TEXT وضعیت داخلی
reason TEXT دلیل رد/لغو
created_at / updated_at INTEGER ثانیهٔ یونیکس

deliveries

ستون نوع توضیح
delivery_id TEXT PK X-Starbot-Delivery
received_at INTEGER زمان دریافت

idem_keys

برای idempotency اختیاری رزرو شده (پیش‌فرض استفاده نمی‌شود).

🧪 تست امضای وب‌هوک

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

⚠️ خطاهای رایج NoaPay

error_code HTTP راه‌حل
INVALID_API_KEY 401 هدر یا کلید اشتباه
API_KEY_DISABLED 401 کلید غیرفعال
API_KEY_PENDING_APPROVAL 403 منتظر تأیید
CUSTOM_GATEWAY_DISABLED 403 درگاه سفارشی فعال نیست
PLATFORM_CARD_NOT_ALLOWED 403 کلید فقط own-card
INVALID_AMOUNT 400 مضربی از unit price نیست
OPEN_INVOICE_EXISTS 409 فاکتور باز موجود
IDEMPOTENCY_CONFLICT 409 همان key، بدنهٔ متفاوت
RATE_LIMIT_EXCEEDED 429 Backoff و تلاش مجدد
NO_CARDS_AVAILABLE 503 کارت دریافت‌کننده موجود نیست
NO_OWNER_CARDS / OWNER_CARDS_PENDING 503 کارت تأییدشده اضافه کنید
BOT_OFFLINE 503 خارج از ساعات کاری
INVOICE_EXPIRED 410 فاکتور منقضی
FILE_TOO_LARGE 413 رسید > ۱۰MB
SIGNATURE_REQUIRED / INVALID_SIGNATURE 401 امضای درخواست اشتباه
NONCE_REPLAYED 401 nonce تکراری

ربات این خطاها را به‌طور خودکار به پیام فارسی قابل‌فهم برای کاربر تبدیل می‌کند.

📈 مانیتورینگ

لاگ‌ها روی stdout:

```
2026-12-03 12:34:56.789012 telegram webhook set to https://bot.example.com/tg/webhook
2026-12-03 12:34:58.123456 HTTP listening on :8080
2026-12-03 12:35:10.456789 webhook for unknown invoice "3f9c..."
2026-12-03 12:35:12.789012 reconcile get 3f9c...: noapay 503 ...
```

بررسی سلامت

```bash
curl -sf http://localhost:8080/healthz && echo OK
```

شمارش سفارش‌ها

```bash
sqlite3 bot.db "SELECT status, COUNT(*) FROM orders GROUP BY status;"
```

آخرین سفارش‌ها

```bash
sqlite3 bot.db "SELECT external_ref, total_toman, status, datetime(created_at,'unixepoch') \
                FROM orders ORDER BY id DESC LIMIT 20;"
```

🐧 استقرار با systemd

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
# کپی bot + .env به /opt/noapaybot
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

🐳 استقرار با Docker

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

💾 پشتیبان‌گیری و بازیابی

پشتیبان سازگار با WAL

```bash
sqlite3 bot.db ".backup '/backup/bot-$(date +%F).db'"
```

کرون روزانه

```cron
0 3 * * * sqlite3 /opt/noapaybot/bot.db ".backup '/backup/bot-$(date +\%F).db'" && find /backup -name 'bot-*.db' -mtime +30 -delete
```

بازیابی

```bash
sudo systemctl stop noapaybot
cp /backup/bot-2026-12-03.db /opt/noapaybot/bot.db
sudo chown noapay:noapay /opt/noapaybot/bot.db
sudo systemctl start noapaybot
```

🧭 توسعهٔ بیشتر

· 🎟️ کد تخفیف (کاهش quantity یا اعتبار داخلی)
· 📦 پلن‌های ثابت (۱ ماهه، ۳ ماهه)
· 👥 پنل ادمین (/admin) برای مشاهدهٔ سفارش‌ها
· 🔔 اعلان به ادمین هنگام پرداخت موفق
· 📊 گزارش فروش روزانه به کانال ادمین
· 🔁 لغو خودکار فاکتورهای منقضی
· 🎁 کد معرف با customer_ref/metadata
· 🌍 i18n
· 🧪 تست یکپارچه با httptest

افزودن card_source: "own"

اگر کلید PLATFORM_CARD_NOT_ALLOWED داد:

```go
reqBody["card_source"] = "own"
```

اطمینان از own_card_allowed: true در GET /api/v2.

تغییر کارت

```go
func (n *NoaPay) ChangeCard(ctx context.Context, id string) (*V2Invoice, error) {
    _, err := n.call(ctx, http.MethodPost, "/invoices/"+id+"/change-card", []byte("{}"), "")
    if err != nil { return nil, err }
    return n.GetInvoice(ctx, id)
}
```

🆘 عیب‌یابی

مشکل علت راه‌حل
ربات ساکت توکن اشتباه یا وب‌هوک ثبت نشده curl https://api.telegram.org/bot<TOKEN>/getMe
401 invalid signature در لاگ سکرت اشتباه یا بدنهٔ تغییر یافته بررسی NOAPAY_WEBHOOK_SECRET (بدون hex-decode)
403 CUSTOM_GATEWAY_DISABLED درگاه سفارشی فعال نیست از NoaPay درخواست فعال‌سازی
400 INVALID_AMOUNT unit price نادرست UNIT_PRICE_TOMAN را با پیام خطا هم‌خوان کنید
کاربر «فاکتور یافت نشد» فاکتور منقضی/لغو شده /order دوباره
وب‌هوک NoaPay دریافت نمی‌شود URL http:// یا localhost فقط https:// عمومی
NONCE_REPLAYED ساعت سرور عقب/جلو فعال‌سازی chrony/ntpdate
RATE_LIMIT_EXCEEDED مکرر حجم زیاد ساخت فاکتور محدودیت ۲۰/دقیقه؛ صف یا صبر

🔗 لینک‌ها

https://t.me/Argneshin
https://t.me/DevParsi
https://noapay.org/docs

· 📚 مستندات NoaPay: noapay.org/docs
· 📢 کانال NoaPay: @noapay
· 🐹 Telego: github.com/mymmrac/telego
· 📱 BotFather: @BotFather
· 🗄️ SQLite Go: modernc.org/sqlite

📄 مجوز

AGPL-3.0 — LICENSE

---

<div align="center">

𝐂𝐨𝐩𝐲𝐫𝐢𝐠𝐡𝐭 © 𝐀𝐫𝐠𝐧𝐞𝐬𝐡𝐢𝐧 · 𝐌𝐚𝐝𝐞 𝐰𝐢𝐭𝐡 𝐂𝐨𝐟𝐟𝐞𝐞 & 𝐂𝐨𝐝𝐞𝐝 𝐛𝐲 𝐃𝐞𝐯𝐏𝐚𝐫𝐬𝐢

کانال · پشتیبانی

</div>
