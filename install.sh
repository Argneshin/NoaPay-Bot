
#!/usr/bin/env bash

set -Eeuo pipefail

# ============================================================
# NoaPay Telegram Bot Installer
# Developed by DevParsi | Argn eshin
# ============================================================

APP_NAME="noapaybot"
APP_USER="noapaybot"
APP_DIR="/opt/noapaybot"
ENV_FILE="/etc/noapaybot.env"
SERVICE_FILE="/etc/systemd/system/noapaybot.service"
GO_MIN_VERSION="1.21"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

success() {
    echo -e "${GREEN}[OK]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
    exit 1
}

cleanup() {
    if [[ -n "${TMP_DIR:-}" && -d "${TMP_DIR:-}" ]]; then
        rm -rf "$TMP_DIR"
    fi
}

trap cleanup EXIT

require_root() {
    [[ "$EUID" -eq 0 ]] || error "Run this installer with sudo or as root."
}

check_os() {
    [[ -f /etc/os-release ]] || error "Unsupported operating system."

    source /etc/os-release

    case "${ID:-}" in
        ubuntu|debian)
            log "Detected: $PRETTY_NAME"
            ;;
        *)
            error "Only Ubuntu and Debian are supported."
            ;;
    esac
}

install_dependencies() {
    log "Installing system dependencies..."

    export DEBIAN_FRONTEND=noninteractive

    apt-get update

    apt-get install -y \
        ca-certificates \
        curl \
        git \
        build-essential \
        sqlite3 \
        libsqlite3-0

    success "System dependencies installed."
}

version_ge() {
    local actual="$1"
    local required="$2"

    [[ "$(printf '%s\n' "$required" "$actual" | sort -V | head -n1)" == "$required" ]]
}

install_go() {
    if command -v go >/dev/null 2>&1; then
        local current
        current="$(go version | awk '{print $3}' | sed 's/^go//')"

        if version_ge "$current" "$GO_MIN_VERSION"; then
            success "Go $current is already installed."
            return
        fi

        warn "Installed Go version is too old: $current"
    fi

    log "Installing Go..."

    local arch
    arch="$(dpkg --print-architecture)"

    case "$arch" in
        amd64) arch="amd64" ;;
        arm64) arch="arm64" ;;
        *)
            error "Unsupported architecture: $arch"
            ;;
    esac

    local go_version
    go_version="$(
        curl -fsSL https://go.dev/VERSION?m=text |
        head -n1
    )"

    [[ "$go_version" =~ ^go[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] ||
        error "Could not determine a valid Go version."

    local archive="${go_version}.linux-${arch}.tar.gz"
    local download_url="https://go.dev/dl/${archive}"

    TMP_DIR="$(mktemp -d)"

    curl -fL "$download_url" -o "$TMP_DIR/go.tar.gz"

    rm -rf /usr/local/go
    tar -C /usr/local -xzf "$TMP_DIR/go.tar.gz"

    ln -sf /usr/local/go/bin/go /usr/local/bin/go
    ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt

    export PATH="/usr/local/go/bin:$PATH"

    success "Go installed: $(go version)"
}

check_source() {
    [[ -f main.go ]] || error "main.go not found. Run installer from project root."

    [[ -f go.mod ]] || error "go.mod not found."

    log "Project source detected."
}

create_user() {
    if ! id "$APP_USER" >/dev/null 2>&1; then
        useradd \
            --system \
            --home-dir "$APP_DIR" \
            --shell /usr/sbin/nologin \
            "$APP_USER"

        success "System user created."
    else
        log "System user already exists."
    fi
}

build_application() {
    log "Preparing application directory..."

    mkdir -p "$APP_DIR"
    mkdir -p "$APP_DIR/data"
    mkdir -p "$APP_DIR/logs"

    log "Copying source files..."

    cp main.go "$APP_DIR/"
    cp go.mod "$APP_DIR/"

    if [[ -f go.sum ]]; then
        cp go.sum "$APP_DIR/"
    fi

    cd "$APP_DIR"

    log "Downloading Go dependencies..."

    go mod download

    log "Building application..."

    CGO_ENABLED=0 \
    GOOS=linux \
    go build \
        -trimpath \
        -ldflags="-s -w" \
        -o "$APP_DIR/$APP_NAME" \
        .

    [[ -x "$APP_DIR/$APP_NAME" ]] ||
        error "Build failed."

    success "Application built successfully."
}

ask_value() {
    local prompt="$1"
    local default="${2:-}"
    local value

    if [[ -n "$default" ]]; then
        read -r -p "$prompt [$default]: " value
        echo "${value:-$default}"
    else
        read -r -p "$prompt: " value
        echo "$value"
    fi
}

ask_secret() {
    local prompt="$1"
    local value

    read -r -s -p "$prompt: " value
    echo >&2
    echo "$value"
}

configure_environment() {
    log "Configuring application environment..."

    local bot_token api_key webhook_secret

    bot_token="$(ask_secret "Telegram Bot Token")"
    api_key="$(ask_secret "NoaPay API Key")"
    webhook_secret="$(ask_secret "NoaPay Webhook Secret")"

    [[ -n "$bot_token" ]] || error "Telegram token is required."
    [[ -n "$api_key" ]] || error "NoaPay API key is required."
    [[ -n "$webhook_secret" ]] || error "NoaPay webhook secret is required."

    local mode
    mode="$(ask_value "Bot mode (polling/webhook)" "polling")"

    [[ "$mode" == "polling" || "$mode" == "webhook" ]] ||
        error "Invalid bot mode."

    local product_name price db_path
    product_name="$(ask_value "Product name" "Premium Subscription")"
    price="$(ask_value "Unit price in Toman" "1000")"
    db_path="$APP_DIR/data/bot.db"

    [[ "$price" =~ ^[0-9]+$ ]] ||
        error "Price must be a positive integer."

    local callback_url=""
    local webhook_url=""
    local listen_addr="127.0.0.1:8080"

    if [[ "$mode" == "webhook" ]]; then
        webhook_url="$(ask_value "Telegram webhook public URL")"
    fi

    callback_url="$(ask_value "NoaPay callback public HTTPS URL (required for real-time callbacks)")"

    if [[ -n "$callback_url" && "$callback_url" != https://* ]]; then
        error "NoaPay callback URL must use HTTPS."
    fi

    if [[ "$mode" == "webhook" && -z "$webhook_url" ]]; then
        error "Telegram webhook URL is required in webhook mode."
    fi

    if [[ "$mode" == "webhook" && "$webhook_url" != https://* ]]; then
        error "Telegram webhook URL must use HTTPS."
    fi

    local bot_webhook_secret=""
    if [[ "$mode" == "webhook" ]]; then
        bot_webhook_secret="$(ask_secret "Telegram webhook secret")"
        [[ -n "$bot_webhook_secret" ]] ||
            error "Telegram webhook secret is required."
    fi

    local base_url
    base_url="$(ask_value "NoaPay API base URL" "https://noapay.org")"

    cat > "$ENV_FILE" <<EOF
TELEGRAM_BOT_TOKEN=$bot_token
NOAPAY_API_KEY=$api_key
NOAPAY_WEBHOOK_SECRET=$webhook_secret

BOT_MODE=$mode

NOAPAY_BASE_URL=$base_url
NOAPAY_CALLBACK_URL=$callback_url

WEBHOOK_PUBLIC_URL=$webhook_url
WEBHOOK_LISTEN_ADDR=$listen_addr

TELEGRAM_WEBHOOK_SECRET=$bot_webhook_secret

PRODUCT_NAME=$product_name
UNIT_PRICE_TOMAN=$price

DB_PATH=$db_path

LOG_LEVEL=info
EOF

    chmod 600 "$ENV_FILE"

    success "Environment configuration created."
}

create_systemd_service() {
    log "Creating systemd service..."

    cat > "$SERVICE_FILE" <<EOF
[Unit]
Description=NoaPay Telegram Payment Bot
After=network-online.target
Wants=network-online.target

[Service]
Type=simple

User=$APP_USER
Group=$APP_USER

WorkingDirectory=$APP_DIR

EnvironmentFile=$ENV_FILE

ExecStart=$APP_DIR/$APP_NAME

Restart=always
RestartSec=5

TimeoutStartSec=30
TimeoutStopSec=30

KillSignal=SIGTERM

NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true

ReadWritePaths=$APP_DIR/data $APP_DIR/logs

LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

    chmod 644 "$SERVICE_FILE"

    systemctl daemon-reload

    success "Systemd service created."
}

set_permissions() {
    log "Setting permissions..."

    chown -R "$APP_USER:$APP_USER" "$APP_DIR"

    chmod 750 "$APP_DIR"
    chmod 750 "$APP_DIR/data"
    chmod 750 "$APP_DIR/logs"
    chmod 750 "$APP_DIR/$APP_NAME"

    success "Permissions configured."
}

start_service() {
    log "Enabling and starting service..."

    systemctl enable "$APP_NAME"
    systemctl restart "$APP_NAME"

    sleep 2

    if systemctl is-active --quiet "$APP_NAME"; then
        success "Bot service is running."
    else
        warn "Service did not start successfully."
        journalctl -u "$APP_NAME" -n 50 --no-pager || true
        error "Installation completed, but service startup failed."
    fi
}

show_summary() {
    echo
    echo "============================================================"
    echo "                 INSTALLATION COMPLETE"
    echo "============================================================"
    echo
    echo "Application : $APP_NAME"
    echo "Directory   : $APP_DIR"
    echo "Environment : $ENV_FILE"
    echo "Database    : $APP_DIR/data/bot.db"
    echo "Service     : $APP_NAME"
    echo
    echo "Useful commands:"
    echo
    echo "  systemctl status $APP_NAME"
    echo "  systemctl restart $APP_NAME"
    echo "  systemctl stop $APP_NAME"
    echo "  journalctl -u $APP_NAME -f"
    echo
    echo "Configuration:"
    echo "  nano $ENV_FILE"
    echo
    echo "============================================================"
}

main() {
    require_root
    check_os
    install_dependencies
    install_go
    check_source
    create_user
    build_application
    configure_environment
    create_systemd_service
    set_permissions
    start_service
    show_summary
}

main "$@"
