🤖 ربات پرداخت NoaPay به زبان Go

ربات فروشگاهی تلگرام با درگاه پرداخت کارت‌به‌کارت NoaPay؛ با معماری تک‌فایل Go، دو حالت اجرا، دیتابیس SQLite، تأیید امضای وب‌هوک، آپلود رسید و ری‌کانسایل خودکار.

<p align="center">
</p>

🚀 شروع سریع

<p align="center">
</p>

✨ ویژگی‌ها

* 🧩 تک‌فایل: تمام منطق برنامه در main.go
* 🔁 دو حالت اجرا: BOT_MODE=polling یا BOT_MODE=webhook
* 🔐 امضای درخواست v2: HMAC-SHA256، Timestamp و Nonce
* 🛡️ تأیید وب‌هوک NoaPay: هدر X-Starbot-Signature-V2، پنجره اعتبار ۳۰۰ ثانیه و مقایسه Constant-Time
* ♻️ Idempotency: جلوگیری از ایجاد فاکتور تکراری و Dedup با X-Starbot-Delivery
* 📸 آپلود رسید پرداخت از تلگرام به NoaPay
* ⏱️ ری‌کانسایل خودکار هر ۱۰ دقیقه
* 💾 SQLite با درایور Pure Go و بدون نیاز به CGO
* 🌐 مسیرهای HTTP: /tg/webhook، /noapay/webhook و /healthz
* 🔄 Retry با Backoff برای خطاهای 429 و 5xx
* 🇮🇷 پیام‌ها و وضعیت‌های فارسی
* 🔢 محاسبات مالی با int64 و واحد تومان

📦 پیش‌نیازها

* Go 1.21 یا بالاتر
* دسترسی به api.telegram.org و noapay.org
* دامنه عمومی با HTTPS معتبر (برای دریافت وب‌هوک NoaPay)
* ربات تلگرام ساخته‌شده با BotFather
* API Key تأییدشده NoaPay و Webhook Secret

🚀 نصب

mkdir noapaybot && cd noapaybot
# فایل main.go را در این مسیر قرار دهید
go mod init noapaybot
go get github.com/mymmrac/telego
go get modernc.org/sqlite
go build -o bot .

تنظیم متغیرهای محیطی

فایل .env:

TELEGRAM_BOT_TOKEN=123456789:AAAaaaBBBbbbCCCcccDDDddd
NOAPAY_API_KEY=a1b2c3d4e5f6...
NOAPAY_WEBHOOK_SECRET=whsec_xxxxxxxxxxxxxxxxxxxxxxxxxxxx
BOT_MODE=polling
NOAPAY_BASE_URL=https://noapay.org
UNIT_PRICE_TOMAN=1000
PRODUCT_NAME=اشتراک ویژه
DB_PATH=bot.db

اجرای برنامه:

set -a
source .env
set +a
./bot

⚙️ متغیرهای محیطی

متغیر	الزامی	پیش‌فرض	توضیحات
TELEGRAM_BOT_TOKEN	بله	—	توکن دریافتی از BotFather
NOAPAY_API_KEY	بله	—	کلید API شصت‌وچهار کاراکتری
NOAPAY_WEBHOOK_SECRET	بله	—	کلید امضای درخواست و تأیید وب‌هوک
BOT_MODE	خیر	polling	حالت اجرا: polling یا webhook
WEBHOOK_PUBLIC_URL	در حالت Webhook	—	آدرس عمومی HTTPS ربات
WEBHOOK_LISTEN_ADDR	خیر	:8080	آدرس شنود HTTP
NOAPAY_BASE_URL	خیر	https://noapay.org	آدرس API درگاه
NOAPAY_CALLBACK_URL	خیر	خودکار	آدرس وب‌هوک NoaPay
DB_PATH	خیر	bot.db	مسیر دیتابیس SQLite
UNIT_PRICE_TOMAN	خیر	1000	قیمت هر واحد به تومان
PRODUCT_NAME	خیر	اشتراک ویژه	نام محصول

🔁 حالت Polling

در این حالت، ربات آپدیت‌های تلگرام را با Polling دریافت می‌کند.

BOT_MODE=polling \
TELEGRAM_BOT_TOKEN=... \
NOAPAY_API_KEY=... \
NOAPAY_WEBHOOK_SECRET=... \
./bot

نکته: برای دریافت وب‌هوک NoaPay همچنان به URL عمومی HTTPS نیاز دارید. می‌توانید از Nginx یا Cloudflare Tunnel برای اتصال به پورت 8080 استفاده کنید.

🌐 حالت Webhook

BOT_MODE=webhook \
WEBHOOK_PUBLIC_URL=https://bot.example.com \
TELEGRAM_BOT_TOKEN=... \
NOAPAY_API_KEY=... \
NOAPAY_WEBHOOK_SECRET=... \
./bot

مسیرهای HTTP

مسیر	متد	کاربرد
/tg/webhook	POST	دریافت آپدیت‌های تلگرام
/noapay/webhook	POST	دریافت رویدادهای NoaPay
/healthz	GET	بررسی سلامت برنامه

🛠️ پیکربندی NoaPay

۱. وارد پنل NoaPay شوید.

۲. از بخش API Keys یک کلید جدید بسازید.

۳. API Key و Webhook Secret را ذخیره کنید.

۴. Return Host را روی دامنه ربات تنظیم کنید.

۵. آدرس Webhook را تنظیم کنید:

https://bot.example.com/noapay/webhook

۶. کلید API را برای تأیید به پشتیبانی NoaPay ارسال کنید.

۷. قابلیت Custom Gateway را برای API v2 فعال کنید.

مستندات: NoaPay API Documentation

🤖 پیکربندی BotFather

دستورات زیر را در BotFather ثبت کنید:

/setcommands
start - شروع
order - خرید
status - وضعیت سفارش‌ها
help - راهنما

🔄 جریان کار

/start
   │
   ▼
انتخاب تعداد
   │
   ▼
POST /api/v2/invoices
   │
   ▼
نمایش کارت + مبلغ دقیق (total_toman) + لینک پرداخت
   │
   ▼
واریز وجه توسط کاربر
   │
   ▼
ارسال تصویر رسید
   │
   ▼
POST /api/v2/invoices/{id}/receipt
   │
   ▼
دریافت وب‌هوک NoaPay
   │
   ▼
confirmed / completed
   │
   ▼
تأیید پرداخت و اطلاع‌رسانی به کاربر

رویدادهای پشتیبانی‌شده

رویداد	نتیجه
order.receipt_sent	رسید در حال بررسی
invoice.confirmed	✅ پرداخت تأیید شد
invoice.completed	✅ پرداخت تکمیل شد
invoice.rejected	❌ پرداخت رد شد
invoice.expired	⏰ فاکتور منقضی شد
invoice.cancelled	🚫 فاکتور لغو شد
order.partial_payment	💸 پرداخت ناقص

📊 وضعیت سفارش‌ها

وضعیت	معنی	نهایی
created	در انتظار ساخت فاکتور	خیر
awaiting_payment	منتظر پرداخت	خیر
under_review	رسید در حال بررسی	خیر
paid	پرداخت تأیید شده	بله
rejected	پرداخت رد شده	بله
expired	فاکتور منقضی شده	بله
cancelled	فاکتور لغو شده	بله
partial_payment	پرداخت ناقص	خیر

توجه: در API v1 مقدار status: "paid" می‌تواند معنای متفاوتی از API v2 داشته باشد. این ربات از API v2 استفاده می‌کند و وضعیت پرداخت را بر اساس رویدادهای معتبر آن مدیریت می‌کند.

🔒 امنیت

امضای درخواست API v2

ساختار Canonical:

canonical = timestamp + "\n" + nonce + "\n" + METHOD + "\n"
          + "/api/v2" + path + "\n" + sha256_hex(raw_body)
signature = HMAC-SHA256(secret, canonical)

هدر درخواست:

X-Starbot-Request-Signature: v1=<hex>

قواعد امنیتی:

* Timestamp با پنجره اعتبار ±۳۰۰ ثانیه
* Nonce یکتا با ۱۶ بایت داده تصادفی و نمایش Hex
* استفاده مستقیم از Webhook Secret به‌عنوان رشته UTF-8
* عدم استفاده از API Key به‌عنوان کلید HMAC

تأیید وب‌هوک NoaPay

هدر:

X-Starbot-Signature-V2: t=<unix>,v1=<hex>

ساختار امضا:

signed   = "<t>.<rawBody>"
expected = HMAC-SHA256(secret, signed)

قواعد تأیید:

* اعتبارسنجی Timestamp با پنجره ±۳۰۰ ثانیه
* استفاده از بدنه خام درخواست (Raw Body)
* مقایسه امضا به روش Constant-Time
* رد درخواست نامعتبر با HTTP 401
* جلوگیری از پردازش مجدد با X-Starbot-Delivery

نکات امنیتی مهم

❌ اشتباه	✅ روش صحیح
امضا روی JSON بازسازی‌شده	امضا روی Raw Bytes
Hex Decode کردن Secret	استفاده از رشته UTF-8
استفاده از API Key برای HMAC	استفاده از Webhook Secret
تأیید پرداخت با return_url	تأیید فقط با رویداد معتبر پرداخت
نمایش amount به‌جای مبلغ نهایی	نمایش total_toman
استفاده از Float برای پول	استفاده از int64
ارسال مبلغ با واحد اشتباه	رعایت واحد مورد انتظار API
قراردادن API Key در کلاینت	نگهداری در Environment
استفاده از HTTP برای وب‌هوک	استفاده از HTTPS عمومی
پردازش طولانی قبل از پاسخ وب‌هوک	پاسخ سریع و پردازش پس‌زمینه

امنیت وب‌هوک تلگرام

* تولید Secret Token تصادفی
* بررسی هدر X-Telegram-Bot-Api-Secret-Token
* رد درخواست‌های فاقد Secret معتبر با HTTP 403

💾 دیتابیس

دیتابیس از SQLite با WAL و busy_timeout استفاده می‌کند.

جدول orders

ستون	نوع	توضیحات
id	INTEGER PK	شناسه داخلی
user_tg_id	INTEGER	شناسه عددی کاربر تلگرام
quantity	INTEGER	تعداد واحد
amount_toman	INTEGER	مبلغ اولیه
total_toman	INTEGER	مبلغ نهایی قابل پرداخت
invoice_id	TEXT UNIQUE	شناسه فاکتور NoaPay v2
external_ref	TEXT UNIQUE	شناسه داخلی سفارش
status	TEXT	وضعیت سفارش
reason	TEXT	دلیل رد یا لغو
created_at	INTEGER	زمان ایجاد
updated_at	INTEGER	آخرین بروزرسانی

جدول deliveries

ستون	نوع	توضیحات
delivery_id	TEXT PK	شناسه X-Starbot-Delivery
received_at	INTEGER	زمان دریافت

جدول idem_keys

جدول رزروشده برای مدیریت کلیدهای Idempotency؛ در نسخه فعلی به‌صورت پیش‌فرض استفاده نمی‌شود.

🧪 تست امضای وب‌هوک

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

اجرای تست:

go test -v -run TestVerifyNoaPayWebhook

⚠️ خطاهای رایج NoaPay

Error Code	HTTP	راه‌حل
INVALID_API_KEY	401	بررسی API Key
API_KEY_DISABLED	401	فعال‌سازی کلید
API_KEY_PENDING_APPROVAL	403	انتظار برای تأیید کلید
CUSTOM_GATEWAY_DISABLED	403	فعال‌سازی Custom Gateway
PLATFORM_CARD_NOT_ALLOWED	403	بررسی مجوز کارت
INVALID_AMOUNT	400	بررسی مبلغ و Unit Price
OPEN_INVOICE_EXISTS	409	بررسی فاکتور باز
IDEMPOTENCY_CONFLICT	409	استفاده از کلید Idempotency صحیح
RATE_LIMIT_EXCEEDED	429	Retry با Backoff
NO_CARDS_AVAILABLE	503	بررسی کارت‌های دریافت‌کننده
NO_OWNER_CARDS	503	افزودن کارت تأییدشده
OWNER_CARDS_PENDING	503	انتظار برای تأیید کارت
BOT_OFFLINE	503	بررسی وضعیت سرویس
INVOICE_EXPIRED	410	ایجاد سفارش جدید
FILE_TOO_LARGE	413	کاهش حجم رسید
SIGNATURE_REQUIRED	401	ارسال امضای معتبر
INVALID_SIGNATURE	401	بررسی Secret و امضا
NONCE_REPLAYED	401	استفاده از Nonce جدید

📈 مانیتورینگ

لاگ‌ها در خروجی استاندارد (stdout) ثبت می‌شوند.

نمونه:

2026-12-03 12:34:56.789012 telegram webhook set to https://bot.example.com/tg/webhook
2026-12-03 12:34:58.123456 HTTP listening on :8080
2026-12-03 12:35:10.456789 webhook for unknown invoice "3f9c..."
2026-12-03 12:35:12.789012 reconcile get 3f9c...: noapay 503 ...

بررسی سلامت

curl -sf http://localhost:8080/healthz && echo OK

شمارش سفارش‌ها

sqlite3 bot.db "SELECT status, COUNT(*) FROM orders GROUP BY status;"

مشاهده آخرین سفارش‌ها

sqlite3 bot.db "SELECT external_ref, total_toman, status, datetime(created_at,'unixepoch') FROM orders ORDER BY id DESC LIMIT 20;"

🐧 استقرار با systemd

فایل /etc/systemd/system/noapaybot.service:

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

نصب و راه‌اندازی:

sudo useradd -r -s /usr/sbin/nologin noapay
sudo mkdir -p /opt/noapaybot
sudo chown noapay:noapay /opt/noapaybot
# کپی فایل bot و .env به مسیر برنامه
sudo systemctl daemon-reload
sudo systemctl enable --now noapaybot
sudo journalctl -u noapaybot -f

🌐 Nginx Reverse Proxy

server {
    listen 443 ssl http2;
    server_name bot.example.com;
    ssl_certificate /etc/letsencrypt/live/bot.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/bot.example.com/privkey.pem;
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 30s;
    }
}

🐳 استقرار با Docker

Dockerfile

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

docker-compose.yml

services:
  noapaybot:
    build: .
    restart: unless-stopped
    env_file:
      - .env
    ports:
      - "8080:8080"
    volumes:
      - ./data:/app/data
    environment:
      DB_PATH: /app/data/bot.db

راه‌اندازی:

docker compose up -d --build
docker compose logs -f

💾 پشتیبان‌گیری و بازیابی

تهیه نسخه پشتیبان سازگار با WAL

sqlite3 bot.db ".backup '/backup/bot-$(date +%F).db'"

پشتیبان‌گیری روزانه با Cron

0 3 * * * sqlite3 /opt/noapaybot/bot.db ".backup '/backup/bot-$(date +\%F).db'" && find /backup -name 'bot-*.db' -mtime +30 -delete

بازیابی

sudo systemctl stop noapaybot
cp /backup/bot-2026-12-03.db /opt/noapaybot/bot.db
sudo chown noapay:noapay /opt/noapaybot/bot.db
sudo systemctl start noapaybot

🧭 توسعه‌های آینده

* 🎟️ سیستم کد تخفیف
* 📦 پلن‌های ثابت اشتراک
* 👥 پنل مدیریت سفارش‌ها
* 🔔 اعلان پرداخت موفق برای مدیر
* 📊 گزارش فروش روزانه
* 🔁 لغو خودکار فاکتورهای منقضی
* 🎁 سیستم کد معرف
* 🌍 پشتیبانی چندزبانه
* 🧪 تست یکپارچه با httptest

افزودن card_source: own

در صورت دریافت خطای PLATFORM_CARD_NOT_ALLOWED:

reqBody["card_source"] = "own"

همچنین مقدار own_card_allowed: true را در پاسخ GET /api/v2 بررسی کنید.

تغییر کارت

func (n *NoaPay) ChangeCard(ctx context.Context, id string) (*V2Invoice, error) {
    _, err := n.call(
        ctx,
        http.MethodPost,
        "/invoices/"+id+"/change-card",
        []byte("{}"),
        "",
    )
    if err != nil {
        return nil, err
    }
    return n.GetInvoice(ctx, id)
}

🆘 عیب‌یابی

مشکل	علت احتمالی	راه‌حل
ربات پاسخ نمی‌دهد	توکن اشتباه یا وب‌هوک ثبت نشده	بررسی getMe و وضعیت ربات
401 invalid signature	Secret اشتباه یا تغییر بدنه	بررسی NOAPAY_WEBHOOK_SECRET
403 CUSTOM_GATEWAY_DISABLED	درگاه سفارشی غیرفعال است	درخواست فعال‌سازی
400 INVALID_AMOUNT	Unit Price نادرست	بررسی تنظیم قیمت
فاکتور یافت نشد	فاکتور منقضی یا لغو شده	ایجاد سفارش جدید
وب‌هوک دریافت نمی‌شود	URL غیرعمومی یا HTTP	استفاده از HTTPS عمومی
NONCE_REPLAYED	Nonce تکراری	تولید Nonce جدید و بررسی ساعت سرور
RATE_LIMIT_EXCEEDED	تعداد درخواست زیاد	استفاده از Backoff و محدودسازی درخواست‌ها

🔗 لینک‌های مرتبط

<p align="center">
</p>

* 📚 مستندات رسمی NoaPay
* 📢 کانال تلگرام NoaPay
* 🐹 کتابخانه Telego
* 📱 ربات BotFather
* 🗄️ SQLite Driver برای Go

📄 مجوز

این پروژه تحت مجوز GNU Affero General Public License v3.0 (AGPL-3.0) منتشر شده است.

مشاهده متن کامل مجوز

⸻

<p align="center">

Copyright © Argneshin

𝐌𝐚𝐝𝐞 𝐰𝐢𝐭𝐡 𝐂𝐨𝐟𝐟𝐞𝐞 & 𝐂𝐨𝐝𝐞𝐝 𝐛𝐲 𝐃𝐞𝐯𝐏𝐚𝐫𝐬𝐢

کانال تلگرام · پشتیبانی

</p>
