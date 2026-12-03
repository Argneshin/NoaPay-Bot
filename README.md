🤖 NoaPay Payment Bot in Go

A customizable Telegram payment bot built with Go, Telego, and NoaPay Custom Gateway API v2.

A lightweight, single-file implementation designed to be reusable across different Telegram stores, subscription services, digital products, and payment-based projects.

<p align="left">
  <a href="https://www.gnu.org/licenses/agpl-3.0">
    <img src="https://img.shields.io/badge/License-AGPL--3.0-blue.svg" alt="AGPL-3.0 License">
  </a>
  <img src="https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.21+">
  <img src="https://img.shields.io/badge/Version-2.0.0-success" alt="Version 2.0.0">
  <img src="https://img.shields.io/badge/Telegram-Telego-26A5E4?logo=telegram&logoColor=white" alt="Telegram Telego">
  <img src="https://img.shields.io/badge/Payment-NoaPay-635BFF" alt="NoaPay">
</p>
<p align="left">
  <a href="https://t.me/Argneshin">
    <img src="https://img.shields.io/badge/Telegram-Argneshin-26A5E4?logo=telegram&logoColor=white" alt="Argneshin">
  </a>
  <a href="https://t.me/DevParsi">
    <img src="https://img.shields.io/badge/Contact-DevParsi-0088CC?logo=telegram&logoColor=white" alt="DevParsi">
  </a>
</p>

⸻

✨ Overview

NoaPay Payment Bot is a configurable Telegram payment solution that connects Telegram bots to the NoaPay Custom Gateway API v2.

It handles the complete payment workflow, from creating an order to generating an invoice, displaying payment information, receiving payment receipts, processing payment notifications, and synchronizing invoice statuses.

The project is intentionally designed around a single main.go file, making it easy to deploy, modify, and integrate into other Go projects.

Key Highlights

* Single-file Go implementation.
* Telegram polling and webhook update modes.
* NoaPay Custom Gateway API v2 integration.
* HMAC-SHA256 request signing.
* Secure NoaPay webhook signature verification.
* SQLite persistent storage.
* Order and invoice management.
* Idempotent invoice creation.
* Receipt submission and processing.
* Partial payment support.
* Automatic invoice reconciliation.
* Configurable product and pricing settings.
* Customizable bot messages and interface.
* Toman-based integer monetary calculations.
* Persian-friendly Telegram messages.
* HTTP health and webhook endpoints.
* Graceful shutdown and configurable server settings.

⸻

📋 Table of Contents

* Requirements
* Features
* Architecture
* Installation
* Configuration
* Running the Bot
* Webhook Configuration
* Payment Workflow
* NoaPay API v2
* Webhook Events
* Payment Statuses
* Security
* Database
* API Endpoints
* Deployment
* Monitoring
* Backup and Restore
* Troubleshooting
* Customization
* Development
* License
* Credits

⸻

📋 Requirements

Requirement	Version / Description
Go	1.21 or newer
Telegram Bot	Token from BotFather
NoaPay	Approved Custom Gateway API v2 access
Database	SQLite
Network	Outbound HTTPS access
Webhook mode	Public HTTPS endpoint
Operating System	Linux, Windows, or macOS

Required Credentials

You need:

1. A Telegram bot token.
2. A NoaPay API key.
3. A NoaPay webhook secret.
4. A public HTTPS callback URL if you want to receive real-time NoaPay notifications.

Important: Telegram polling and NoaPay webhooks are two separate mechanisms. Enabling Telegram polling does not automatically provide a public HTTP endpoint for NoaPay callbacks.

⸻

🚀 Features

Telegram Integration

* Long polling support.
* Telegram webhook support.
* Command and callback-query handling.
* Inline keyboard navigation.
* Configurable bot interface.
* Order and payment status messages.
* Receipt submission through Telegram.
* Persian-language message support.

NoaPay Integration

* NoaPay Custom Gateway API v2.
* Signed API requests.
* Invoice creation.
* Invoice retrieval.
* Invoice cancellation.
* Card information retrieval.
* Receipt upload.
* Card-change support when available.
* Partial payment handling.
* Payment status synchronization.
* Automatic reconciliation.

Database

* SQLite storage.
* Persistent orders and invoices.
* Delivery tracking.
* Idempotency records.
* Order status management.
* Restart-safe operation.

Security

* HMAC-SHA256 request signatures.
* Webhook signature verification.
* Timestamp validation.
* Nonce replay protection.
* Constant-time signature comparison.
* Request and upload size limits.
* Environment-based secret management.
* Duplicate event protection.

⸻

🏗 Architecture

The application consists of one Go source file:

noapay-payment-bot/
├── main.go
├── go.mod
├── go.sum
├── .env
└── bot.db

File	Description
main.go	Complete bot implementation
go.mod	Go module dependencies
go.sum	Dependency checksums
.env	Runtime configuration
bot.db	SQLite database

The application communicates with three primary services:

                 Telegram Users
                       |
                       v
                Telegram Bot API
                       |
                       v
                 +-----------+
                 |  Go Bot   |
                 | main.go   |
                 +-----------+
                    /   \
                   /     \
                  v       v
             SQLite DB   NoaPay API
                            |
                            v
                     Payment Gateway
                            |
                            v
                     NoaPay Webhook
                            |
                            v
                        Go Bot

⸻

📦 Installation

1. Install Go

Download Go from:

https://go.dev/dl/

Verify the installation:

go version

2. Create the Project

mkdir noapay-payment-bot
cd noapay-payment-bot
go mod init noapay-payment-bot

3. Install Dependencies

go get github.com/mymmrac/telego
go get modernc.org/sqlite

4. Add the Source Code

Create:

touch main.go

Place the complete application source code inside main.go.

5. Build

go mod tidy
go build -o noapay-bot .

Run:

./noapay-bot

On Windows:

go build -o noapay-bot.exe .
.\noapay-bot.exe

⸻

⚙️ Configuration

The bot is designed to be configurable through environment variables.

You should not need to modify the source code for ordinary changes such as product name, price, bot messages, currency labels, or runtime settings.

Create a .env file or export the variables directly in your hosting environment.

Example .env

# ==========================================
# APPLICATION
# ==========================================
APP_ENV=production
APP_NAME=NoaPay Payment Bot
APP_VERSION=2.0.0
LOG_LEVEL=info
# ==========================================
# TELEGRAM
# ==========================================
TELEGRAM_BOT_TOKEN=YOUR_TELEGRAM_BOT_TOKEN
TELEGRAM_BOT_USERNAME=YourBotUsername
BOT_MODE=polling
BOT_NAME=My Store
BOT_DESCRIPTION=Welcome to our online store.
WELCOME_TEXT=Welcome! Choose a product to continue.
# ==========================================
# NOAPAY
# ==========================================
NOAPAY_API_KEY=YOUR_NOAPAY_API_KEY
NOAPAY_WEBHOOK_SECRET=YOUR_NOAPAY_WEBHOOK_SECRET
NOAPAY_BASE_URL=https://noapay.org
NOAPAY_CALLBACK_URL=https://example.com/noapay/webhook
NOAPAY_CARD_SOURCE=platform
NOAPAY_ON_OPEN_INVOICE=reject
NOAPAY_FEE_ON_USER=false
NOAPAY_SPLIT_FEE=false
# ==========================================
# HTTP SERVER
# ==========================================
HTTP_ENABLED=true
HTTP_LISTEN_ADDR=127.0.0.1:8080
WEBHOOK_PUBLIC_URL=https://example.com
WEBHOOK_SECRET=
# ==========================================
# DATABASE
# ==========================================
DB_PATH=bot.db
# ==========================================
# PRODUCT
# ==========================================
PRODUCT_NAME=Premium Subscription
PRODUCT_DESCRIPTION=Premium access subscription
UNIT_PRICE_TOMAN=100000
CURRENCY_LABEL=تومان
ORDER_MIN_QUANTITY=1
ORDER_MAX_QUANTITY=100
# ==========================================
# RECONCILIATION
# ==========================================
RECONCILE_ENABLED=true
RECONCILE_INTERVAL=10m
# ==========================================
# UPLOADS
# ==========================================
MAX_RECEIPT_SIZE=10485760

Configuration note: The variables above describe the intended configuration interface. Only variables actually read by the particular main.go build take effect. Check the source code’s environment-variable definitions before relying on optional settings.

Environment Variables

Application

Variable	Description	Example
APP_ENV	Runtime environment	production
APP_NAME	Application name	NoaPay Payment Bot
APP_VERSION	Application version	2.0.0
LOG_LEVEL	Logging verbosity	info

Telegram

Variable	Description
TELEGRAM_BOT_TOKEN	Telegram bot token
TELEGRAM_BOT_USERNAME	Bot username
BOT_MODE	polling or webhook
BOT_NAME	Display name
BOT_DESCRIPTION	Bot description
WELCOME_TEXT	Welcome message

NoaPay

Variable	Description
NOAPAY_API_KEY	NoaPay API key
NOAPAY_WEBHOOK_SECRET	NoaPay signing and webhook secret
NOAPAY_BASE_URL	NoaPay API base URL
NOAPAY_CALLBACK_URL	Public NoaPay callback URL
NOAPAY_CARD_SOURCE	platform or own
NOAPAY_ON_OPEN_INVOICE	Behavior when an invoice is already open
NOAPAY_FEE_ON_USER	Whether the fee is charged to the user
NOAPAY_SPLIT_FEE	Whether the fee is split

HTTP Server

Variable	Description
HTTP_ENABLED	Enable the HTTP server
HTTP_LISTEN_ADDR	HTTP bind address
WEBHOOK_PUBLIC_URL	Public base URL
WEBHOOK_SECRET	Optional Telegram webhook secret, if implemented

Database

Variable	Description
DB_PATH	SQLite database location

Product

Variable	Description
PRODUCT_NAME	Product title
PRODUCT_DESCRIPTION	Product description
UNIT_PRICE_TOMAN	Unit price in Toman
CURRENCY_LABEL	Display currency
ORDER_MIN_QUANTITY	Minimum order quantity
ORDER_MAX_QUANTITY	Maximum order quantity

Reconciliation and Uploads

Variable	Description
RECONCILE_ENABLED	Enable invoice reconciliation
RECONCILE_INTERVAL	Reconciliation interval
MAX_RECEIPT_SIZE	Maximum receipt size in bytes

Monetary Values

All monetary calculations should use integer values.

For example:

UNIT_PRICE_TOMAN=100000

For a quantity of three:

100,000 × 3 = 300,000 Toman

Avoid floating-point calculations for financial values.

⸻

▶️ Running the Bot

The application supports two Telegram update modes.

Polling Mode

BOT_MODE=polling

Run:

./noapay-bot

In this mode, the application retrieves Telegram updates using long polling.

NoaPay callbacks still require an HTTP server.

For real-time payment notifications, the application must also expose a public HTTPS endpoint and the callback URL must point to it.

If callbacks are not configured, reconciliation can be used as a fallback for synchronizing invoice statuses, provided the application has the required reconciliation functionality enabled.

Telegram Webhook Mode

BOT_MODE=webhook

In webhook mode, Telegram sends updates to your configured public endpoint.

You must configure:

* A public HTTPS domain.
* A valid Telegram webhook URL.
* A reachable HTTP server.
* Correct reverse-proxy routing.

Telegram webhook configuration and NoaPay webhook configuration are separate.

⸻

🌐 Webhook Configuration

Telegram Webhook

Telegram sends updates to your application through its configured webhook endpoint.

The endpoint must:

* Be reachable over HTTPS.
* Accept Telegram POST requests.
* Validate requests appropriately.
* Respond quickly.
* Avoid exposing internal errors.

NoaPay Webhook

NoaPay sends payment events to:

POST /noapay/webhook

Example callback URL:

https://example.com/noapay/webhook

The callback URL must be publicly accessible over HTTPS.

Important Deployment Rule

Even if the Telegram bot runs in polling mode, the NoaPay webhook endpoint must remain reachable.

A typical deployment can use:

Telegram Polling
       |
       v
    Go Bot
       |
       +------ NoaPay API
       |
       +------ HTTP Server
                    |
                    v
             /noapay/webhook

⸻

💳 Payment Workflow

The typical user flow:

/start
   |
   v
Select Product
   |
   v
Choose Quantity
   |
   v
Create Order
   |
   v
Create NoaPay Invoice
   |
   v
Display Payment Information
   |
   v
Upload Payment Receipt
   |
   v
NoaPay Reviews Payment
   |
   v
Payment Confirmation
   |
   v
Update Order Status

Step-by-Step

1. The user starts the Telegram bot.
2. The bot displays the configured product.
3. The user selects a quantity.
4. The application calculates the order amount.
5. The bot creates an order in SQLite.
6. The application creates a NoaPay invoice.
7. Payment details are displayed to the user.
8. The user uploads a payment receipt.
9. The application submits the receipt to NoaPay.
10. NoaPay processes the payment.
11. NoaPay sends a signed webhook notification.
12. The application verifies the notification.
13. The invoice and order statuses are synchronized.
14. The user receives a payment confirmation.

Partial Payments

NoaPay v2 supports partial payment workflows.

When an invoice is partially paid:

* The invoice must not be marked as fully paid.
* The remaining amount should be displayed.
* Additional receipt submissions should be associated with the same invoice.
* The order must remain pending until the payment is confirmed as complete.

⸻

🔐 NoaPay API v2 Integration

The application integrates with the NoaPay Custom Gateway API v2.

Base URL:

https://noapay.org

Capability Check

The v2 integration should verify API capabilities through:

GET /api/v2

This endpoint is the exception to the signed-request requirement.

Request Authentication

All other v2 requests must be signed using the NoaPay webhook secret.

Required headers include:

X-API-Key: YOUR_API_KEY
X-Starbot-Timestamp: 1730000000
X-Starbot-Nonce: unique-random-nonce
X-Starbot-Signature: v1=SIGNATURE_HEX

The exact header names must match the NoaPay v2 integration contract.

Canonical Request

The signature is calculated from:

timestamp
nonce
HTTP_METHOD
path_with_query
sha256_hex(raw_body)

The canonical string is constructed using newline separators:

timestamp + "\n" +
nonce + "\n" +
METHOD + "\n" +
path_with_query + "\n" +
sha256_hex(raw_body)

The final signature is:

HMAC-SHA256(webhook_secret, canonical_request)

The hexadecimal digest is sent using the required signature header.

Invoice Creation

POST /api/v2/invoices

Invoice creation supports:

* Telegram user identification.
* External order references.
* Amount in Toman.
* Quantity-based pricing.
* Callback URL.
* Return URL.
* Metadata.
* Card source selection.
* Existing invoice behavior.
* Fee configuration.

Idempotency

Invoice creation should include:

Idempotency-Key: unique-order-key

The key must be unique for the logical operation and must remain the same when retrying that same operation.

A retry must not accidentally create another invoice.

Receipt Upload

POST /api/v2/invoices/{invoice_id}/receipt

Supported formats:

* JPEG
* PNG
* WebP

Maximum multipart upload size:

10 MB

JSON Base64 receipt uploads have a smaller request limit and should not be used for large files.

Invoice Retrieval

GET /api/v2/invoices/{invoice_id}

The application should use invoice retrieval to synchronize local status with NoaPay.

Invoice Cancellation

POST /api/v2/invoices/{invoice_id}/cancel

Cancellation should only be performed when allowed by the current invoice state and NoaPay API response.

Card Change

NoaPay may allow changing the assigned card for an invoice.

The application should check:

can_change_card

before displaying or executing the card-change action.

⸻

🔔 Webhook Events

NoaPay v2 webhook payloads include API version and invoice information.

Example event structure:

{
  "api_version": 2,
  "event": "invoice.confirmed",
  "delivery_id": "delivery_123",
  "external_ref": "order_123",
  "invoice": {
    "id": "invoice_123",
    "status": "paid"
  },
  "paid_toman": 100000,
  "remaining_toman": 0
}

The exact payload fields depend on the event type.

Important Events

Event	Description
invoice.confirmed	Payment confirmed
invoice.completed	Invoice completed
invoice.updated	Invoice information updated
invoice.rejected	Receipt or payment rejected
invoice.partial_payment	Partial payment received
invoice.expired	Invoice expired
invoice.cancelled	Invoice cancelled

Webhook Processing Rules

A robust webhook handler should:

1. Accept only the expected HTTP method.
2. Limit the request body size.
3. Read the raw body without modifying it.
4. Verify the signature.
5. Validate the timestamp.
6. Prevent nonce replay.
7. Deduplicate deliveries.
8. Verify invoice and external order references.
9. Validate payment amounts.
10. Apply valid state transitions.
11. Persist changes before acknowledging success.
12. Return a successful 2xx response only after safe processing.

A duplicate delivery should not result in duplicate order fulfillment or duplicate payment notifications.

⸻

📊 Payment Statuses

NoaPay v2 uses normalized invoice statuses.

Status	Meaning
awaiting_payment	Waiting for payment
under_review	Receipt submitted and under review
paid	Payment confirmed
rejected	Payment rejected
partial_payment	Partial payment received
expired	Invoice expired
cancelled	Invoice cancelled

Important Distinction

A receipt being uploaded does not mean the payment is complete.

The application must only consider an invoice paid after NoaPay confirms the payment through a verified webhook or a trusted invoice retrieval response.

State Transition Safety

The application should prevent invalid transitions.

For example:

* A paid invoice must not become pending because of a delayed event.
* A cancelled invoice must not be reopened by an outdated notification.
* A duplicate paid event must not trigger fulfillment again.
* A partial payment must not be treated as full payment.

⸻

🛡 Security

Security is essential because the application processes payment information and user-submitted files.

API Credentials

Never hardcode the following values:

* Telegram bot token.
* NoaPay API key.
* NoaPay webhook secret.
* Database credentials.
* Other private configuration values.

Use environment variables or a protected configuration system.

Never publish .env files.

Request Signing

NoaPay API requests must use the required HMAC-SHA256 signing procedure.

The application should:

* Generate unique nonces.
* Validate timestamps.
* Use the exact request path and query string.
* Hash the exact raw request body.
* Compare signatures in constant time.

Webhook Verification

NoaPay webhook signatures must be checked before processing any event.

For the v1-style webhook signature format documented by NoaPay:

t=<10-digit-timestamp>,v1=<64-character-hex-signature>

The signed content is:

timestamp + "." + raw_request_body

Verification should:

* Reject malformed signatures.
* Reject timestamps outside the allowed window.
* Calculate HMAC-SHA256 using the configured secret.
* Compare signatures using constant-time comparison.
* Reject duplicate delivery IDs.

Use the signature format appropriate to the webhook protocol actually enabled for the API integration. Do not mix the v1-style webhook format with the v2 API request-signing format.

Receipt Upload Security

Receipt uploads should be restricted by:

* Maximum file size.
* Allowed MIME types.
* File signature validation.
* Safe temporary-file handling.
* Controlled upload destinations.
* Ownership checks.

Do not trust the filename or MIME type supplied by the Telegram client alone.

Telegram Access Control

Order and invoice information must only be accessible to the relevant user or an authorized administrator.

Private order details should not be exposed in group chats.

Callback handlers must verify:

* Callback data format.
* Order existence.
* User ownership.
* Current order state.

HTTP Security

Production deployments should use HTTPS.

The application should also implement:

* Request timeouts.
* Body size limits.
* Controlled error responses.
* Rate limiting where appropriate.
* Graceful shutdown.
* Secure reverse-proxy configuration.

⸻

🗄 Database

The application uses SQLite through:

modernc.org/sqlite

SQLite is embedded and does not require a separate database server.

Main Data Structures

The database should persist the following logical entities:

Entity	Purpose
orders	Customer orders and order states
deliveries	Webhook delivery deduplication
idem_keys	Idempotency records

Orders

Order records should contain information such as:

* Internal order ID.
* Telegram user ID.
* Product name.
* Quantity.
* Unit price.
* Total amount.
* NoaPay invoice ID.
* External reference.
* Order status.
* Creation timestamp.
* Last update timestamp.

Deliveries

Webhook delivery records prevent duplicate processing.

Each delivery identifier should be stored only once.

Idempotency Records

Idempotency records protect against repeated requests and accidental duplicate invoice creation.

Database Safety

For production use:

* Keep the database outside publicly accessible web directories.
* Back up the database regularly.
* Avoid manually editing active database files.
* Use transactions for related state changes.
* Ensure database writes are safe under concurrent requests.

⸻

🌐 HTTP Endpoints

The application may expose the following routes, depending on its configured runtime mode.

Method	Endpoint	Purpose
POST	/tg/webhook	Telegram webhook updates
POST	/noapay/webhook	NoaPay payment notifications
GET	/healthz	Health check

Health Check

Example:

curl -i https://example.com/healthz

Expected behavior: a successful response when the HTTP service is healthy.

The health endpoint should not expose secrets, API keys, database contents, or internal stack traces.

⸻

🚀 Deployment

Linux Server

Build the application:

go build -o noapay-bot .

Run:

./noapay-bot

For long-running production deployments, use a service manager such as systemd.

systemd Example

Create:

/etc/systemd/system/noapay-bot.service

Example:

[Unit]
Description=NoaPay Telegram Payment Bot
After=network.target
[Service]
Type=simple
WorkingDirectory=/opt/noapay-bot
ExecStart=/opt/noapay-bot/noapay-bot
Restart=always
RestartSec=5
EnvironmentFile=/opt/noapay-bot/.env
User=bot
Group=bot
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=full
ProtectHome=true
[Install]
WantedBy=multi-user.target

Enable and start:

sudo systemctl daemon-reload
sudo systemctl enable noapay-bot
sudo systemctl start noapay-bot

Check status:

sudo systemctl status noapay-bot

View logs:

sudo journalctl -u noapay-bot -f

Nginx Reverse Proxy

Example configuration:

server {
    listen 443 ssl http2;
    server_name example.com;
    location /noapay/webhook {
        proxy_pass http://127.0.0.1:8080/noapay/webhook;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto https;
        proxy_connect_timeout 5s;
        proxy_read_timeout 10s;
    }
    location /tg/webhook {
        proxy_pass http://127.0.0.1:8080/tg/webhook;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto https;
        proxy_connect_timeout 5s;
        proxy_read_timeout 10s;
    }
    location /healthz {
        proxy_pass http://127.0.0.1:8080/healthz;
    }
}

Configure TLS certificates and redirect HTTP traffic to HTTPS.

Only expose the routes required by your deployment.

⸻

📈 Monitoring

Monitor the following metrics and events:

* Bot startup and shutdown.
* Telegram API errors.
* NoaPay API errors.
* Invoice creation failures.
* Receipt upload failures.
* Invalid webhook signatures.
* Duplicate webhook deliveries.
* Payment status transitions.
* Reconciliation failures.
* Database errors.
* HTTP server health.

Never log:

* Telegram bot tokens.
* NoaPay API keys.
* Webhook secrets.
* Full payment credentials.
* Sensitive user-submitted data unless strictly necessary.

⸻

💾 Backup and Restore

The SQLite database contains important order and payment information.

Backup

Stop the bot before copying the database, or use SQLite’s online backup facilities.

Basic stopped-service backup:

cp bot.db bot.db.backup

Restore

Stop the application:

sudo systemctl stop noapay-bot

Restore the database:

cp bot.db.backup bot.db

Start the application:

sudo systemctl start noapay-bot

Keep backups in a secure location and test restoration periodically.

⸻

🔧 Troubleshooting

Telegram Bot Does Not Respond

Check:

* TELEGRAM_BOT_TOKEN.
* Telegram API connectivity.
* BOT_MODE.
* Application logs.
* Whether another process is polling the same bot.

NoaPay Authentication Failed

Check:

* NOAPAY_API_KEY.
* NOAPAY_WEBHOOK_SECRET.
* API access permissions.
* Request signature generation.
* Server time synchronization.

NoaPay Webhook Is Not Received

Check:

* Public HTTPS accessibility.
* NOAPAY_CALLBACK_URL.
* Reverse-proxy routing.
* Firewall rules.
* HTTP server status.
* NoaPay callback configuration.

Remember that Telegram polling does not replace the NoaPay webhook HTTP server.

Invoice Creation Fails

Check:

* API key permissions.
* Custom Gateway access.
* Invoice amount.
* Required request fields.
* Request signature.
* Existing open invoices.
* Idempotency key conflicts.

Receipt Upload Fails

Check:

* Supported image format.
* Maximum file size.
* Multipart field name.
* Invoice state.
* Telegram file retrieval.
* NoaPay API response.

Payment Is Not Confirmed

Check:

* NoaPay webhook delivery history.
* Webhook signature verification.
* Invoice retrieval response.
* Payment amount.
* Partial payment status.
* Reconciliation logs.

Do not manually mark an invoice paid just because a user claims to have completed the transfer.

⸻

🧩 Customization

The application is intended to be adapted for different products and services.

Common customization areas include:

Product Information

Change:

* Product name.
* Product description.
* Unit price.
* Currency label.
* Minimum and maximum quantity.

Telegram Interface

Customize:

* Welcome message.
* Product selection buttons.
* Payment instructions.
* Receipt submission messages.
* Payment confirmation messages.
* Error messages.
* Inline keyboard labels.

Payment Configuration

Configure:

* NoaPay card source.
* Existing invoice behavior.
* Fee handling.
* Callback URL.
* Invoice validity settings, if supported by the API.

Additional Features

Potential extensions include:

* Multiple products.
* Subscription plans.
* Discount codes.
* Referral programs.
* Admin dashboard.
* Order history.
* Sales reports.
* Automatic fulfillment.
* Multi-language support.
* Multiple payment providers.
* Customer notifications.

These are extension ideas, not a claim that every feature is included in the base implementation.

⸻

🧪 Development

Format the source:

gofmt -w main.go

Check dependencies:

go mod tidy

Run static analysis:

go vet ./...

Run tests:

go test ./...

Build:

go build -o noapay-bot .

Recommended Test Coverage

A production-ready implementation should test:

* Request signature generation.
* Request signature verification.
* Webhook signature verification.
* Timestamp expiration.
* Nonce replay detection.
* Delivery deduplication.
* Invoice idempotency.
* Order ownership.
* Partial payment handling.
* Duplicate paid events.
* Invalid state transitions.
* Receipt size validation.
* Database transaction behavior.
* Reconciliation behavior.

⸻

📚 Useful Links

Resource	Link
Argn eshin Telegram Channel	https://t.me/Argneshin
DevParsi Contact	https://t.me/DevParsi
NoaPay Website	https://noapay.org
Telego	https://github.com/mymmrac/telego
Go Documentation	https://go.dev/doc/
Go Downloads	https://go.dev/dl/
SQLite	https://www.sqlite.org/
Telegram Bot API	https://core.telegram.org/bots/api
Telegram BotFather	https://t.me/BotFather

⸻

📄 License

This project is distributed under the GNU Affero General Public License v3.0 (AGPL-3.0).

You may use, modify, and redistribute the project under the terms of the license.

See the LICENSE file for details.

⸻

❤️ Credits

Built with:

* Go
* Telego
* SQLite
* NoaPay

<p align="center">
  <strong>𝐂𝐨𝐩𝐲𝐫𝐢𝐠𝐡𝐭 © 𝐀𝐫𝐠𝐧𝐞𝐬𝐡𝐢𝐧 · 𝐌𝐚𝐝𝐞 𝐰𝐢𝐭𝐡 𝐂𝐨𝐟𝐟𝐞𝐞 & 𝐂𝐨𝐝𝐞𝐝 𝐛𝐲 𝐃𝐞𝐯𝐏𝐚𝐫𝐬𝐢</strong>
  <br>
  <a href="https://t.me/Argneshin">Telegram Channel</a>
  ·
  <a href="https://t.me/DevParsi">Support</a>
</p>
