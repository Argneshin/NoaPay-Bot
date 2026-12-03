package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	_ "modernc.org/sqlite"
)

type Config struct {
	TelegramToken       string
	BotMode             string
	BotName             string
	StoreName           string
	ProductName         string
	ProductDescription  string
	SupportUsername     string
	WelcomeText         string
	PaymentText         string
	SuccessText         string
	ReceiptText         string
	FooterText          string
	CurrencyName        string
	UnitPrice           int64
	MinQuantity         int64
	MaxQuantity         int64
	QuantityOptions     []int64
	AdminIDs            map[int64]bool
	NoaPayAPIKey        string
	NoaPaySecret        string
	NoaPayBaseURL       string
	NoaPayCallbackURL   string
	NoaPayCardSource    string
	NoaPayFeeOnUser     bool
	NoaPayOnOpenInvoice string
	DBPath              string
	HTTPAddr            string
	PublicURL           string
	TelegramWebhookPath string
	NoaPayWebhookPath   string
	HealthPath          string
	TelegramSecret      string
	ReconcileInterval   time.Duration
	HTTPTimeout         time.Duration
	RequestTimeout      time.Duration
	MaxReceiptBytes     int64
	MaxWebhookBytes     int64
	MaxOrdersPerPage    int
	LogLevel            string
}

func env(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func envBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func envInt(key string, fallback int64) int64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

func parseIDs(v string) map[int64]bool {
	out := make(map[int64]bool)
	for _, p := range strings.Split(v, ",") {
		n, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err == nil && n > 0 {
			out[n] = true
		}
	}
	return out
}

func parseQuantities(v string) []int64 {
	var out []int64
	seen := map[int64]bool{}
	for _, p := range strings.Split(v, ",") {
		n, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err == nil && n > 0 && !seen[n] {
			out = append(out, n)
			seen[n] = true
		}
	}
	return out
}

func loadConfig() (Config, error) {
	c := Config{
		TelegramToken:       env("TELEGRAM_BOT_TOKEN", ""),
		BotMode:             strings.ToLower(env("BOT_MODE", "polling")),
		BotName:             env("BOT_NAME", "فروشگاه"),
		StoreName:           env("STORE_NAME", "فروشگاه"),
		ProductName:         env("PRODUCT_NAME", "اشتراک"),
		ProductDescription:  env("PRODUCT_DESCRIPTION", ""),
		SupportUsername:     strings.TrimPrefix(env("SUPPORT_USERNAME", ""), "@"),
		WelcomeText:         env("WELCOME_TEXT", ""),
		PaymentText:         env("PAYMENT_TEXT", ""),
		SuccessText:         env("SUCCESS_TEXT", ""),
		ReceiptText:         env("RECEIPT_TEXT", ""),
		FooterText:          env("FOOTER_TEXT", ""),
		CurrencyName:        env("CURRENCY_NAME", "تومان"),
		UnitPrice:           envInt("UNIT_PRICE_TOMAN", 1000),
		MinQuantity:         envInt("MIN_QUANTITY", 1),
		MaxQuantity:         envInt("MAX_QUANTITY", 100),
		QuantityOptions:     parseQuantities(env("QUANTITY_OPTIONS", "1,2,3,5,10")),
		AdminIDs:            parseIDs(os.Getenv("ADMIN_IDS")),
		NoaPayAPIKey:        env("NOAPAY_API_KEY", ""),
		NoaPaySecret:        env("NOAPAY_WEBHOOK_SECRET", ""),
		NoaPayBaseURL:       strings.TrimRight(env("NOAPAY_BASE_URL", "https://noapay.org"), "/"),
		NoaPayCallbackURL:   env("NOAPAY_CALLBACK_URL", ""),
		NoaPayCardSource:    env("NOAPAY_CARD_SOURCE", "platform"),
		NoaPayFeeOnUser:     envBool("NOAPAY_FEE_ON_USER", false),
		NoaPayOnOpenInvoice: env("NOAPAY_ON_OPEN_INVOICE", "reject"),
		DBPath:              env("DB_PATH", "bot.db"),
		HTTPAddr:            env("HTTP_ADDR", ":8080"),
		PublicURL:           strings.TrimRight(env("WEBHOOK_PUBLIC_URL", ""), "/"),
		TelegramWebhookPath: env("TELEGRAM_WEBHOOK_PATH", "/tg/webhook"),
		NoaPayWebhookPath:   env("NOAPAY_WEBHOOK_PATH", "/noapay/webhook"),
		HealthPath:          env("HEALTH_PATH", "/healthz"),
		TelegramSecret:      env("TELEGRAM_WEBHOOK_SECRET", ""),
		ReconcileInterval:   envDuration("RECONCILE_INTERVAL", 2*time.Minute),
		HTTPTimeout:         envDuration("HTTP_TIMEOUT", 25*time.Second),
		RequestTimeout:      envDuration("REQUEST_TIMEOUT", 20*time.Second),
		MaxReceiptBytes:     envInt("MAX_RECEIPT_BYTES", 10<<20),
		MaxWebhookBytes:     envInt("MAX_WEBHOOK_BYTES", 1<<20),
		MaxOrdersPerPage:    int(envInt("MAX_ORDERS_PER_PAGE", 10)),
		LogLevel:            env("LOG_LEVEL", "info"),
	}
	if c.TelegramToken == "" || c.NoaPayAPIKey == "" || c.NoaPaySecret == "" {
		return c, errors.New("TELEGRAM_BOT_TOKEN, NOAPAY_API_KEY and NOAPAY_WEBHOOK_SECRET are required")
	}
	if c.BotMode != "polling" && c.BotMode != "webhook" {
		return c, errors.New("BOT_MODE must be polling or webhook")
	}
	if c.UnitPrice <= 0 || c.MinQuantity <= 0 || c.MaxQuantity < c.MinQuantity {
		return c, errors.New("invalid product price or quantity limits")
	}
	if c.NoaPayCardSource != "platform" && c.NoaPayCardSource != "own" {
		return c, errors.New("NOAPAY_CARD_SOURCE must be platform or own")
	}
	if c.NoaPayOnOpenInvoice != "reject" && c.NoaPayOnOpenInvoice != "return_existing" &&
		c.NoaPayOnOpenInvoice != "cancel_previous" && c.NoaPayOnOpenInvoice != "allow" {
		return c, errors.New("invalid NOAPAY_ON_OPEN_INVOICE")
	}
	if c.NoaPayCallbackURL == "" && c.PublicURL != "" {
		c.NoaPayCallbackURL = c.PublicURL + c.NoaPayWebhookPath
	}
	if c.NoaPayCallbackURL == "" {
		return c, errors.New("NOAPAY_CALLBACK_URL or WEBHOOK_PUBLIC_URL is required")
	}
	u, err := url.Parse(c.NoaPayCallbackURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return c, errors.New("NOAPAY_CALLBACK_URL must be a public HTTPS URL")
	}
	if c.BotMode == "webhook" && c.PublicURL == "" {
		return c, errors.New("WEBHOOK_PUBLIC_URL is required in webhook mode")
	}
	if c.TelegramSecret == "" {
		c.TelegramSecret = randomHex(32)
	}
	if c.MaxReceiptBytes <= 0 || c.MaxReceiptBytes > 10<<20 {
		c.MaxReceiptBytes = 10 << 20
	}
	if c.MaxWebhookBytes <= 0 {
		c.MaxWebhookBytes = 1 << 20
	}
	if c.MaxOrdersPerPage < 1 || c.MaxOrdersPerPage > 50 {
		c.MaxOrdersPerPage = 10
	}
	return c, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

type Order struct {
	ID         int64
	UserTG     int64
	Quantity   int64
	Amount     int64
	Total      int64
	Paid       int64
	Remaining  int64
	InvoiceID  string
	External   string
	Status     string
	Reason     string
	CreatedAt  int64
	UpdatedAt  int64
}

type Store struct {
	db *sql.DB
}

func openStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	schema := `
CREATE TABLE IF NOT EXISTS orders (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 user_tg_id INTEGER NOT NULL,
 quantity INTEGER NOT NULL,
 amount_toman INTEGER NOT NULL,
 total_toman INTEGER NOT NULL DEFAULT 0,
 paid_toman INTEGER NOT NULL DEFAULT 0,
 remaining_toman INTEGER NOT NULL DEFAULT 0,
 invoice_id TEXT UNIQUE,
 external_ref TEXT NOT NULL UNIQUE,
 status TEXT NOT NULL,
 reason TEXT NOT NULL DEFAULT '',
 created_at INTEGER NOT NULL,
 updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_tg_id,id DESC);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status,updated_at);
CREATE TABLE IF NOT EXISTS deliveries (
 delivery_id TEXT PRIMARY KEY,
 received_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS notifications (
 notification_key TEXT PRIMARY KEY,
 created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS receipts (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 external_ref TEXT NOT NULL,
 receipt_key TEXT NOT NULL UNIQUE,
 status TEXT NOT NULL,
 created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS settings (
 key TEXT PRIMARY KEY,
 value TEXT NOT NULL
);
`
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) CreateOrder(ctx context.Context, o *Order) error {
	now := time.Now().Unix()
	o.CreatedAt, o.UpdatedAt = now, now
	res, err := s.db.ExecContext(ctx, `INSERT INTO orders
(user_tg_id,quantity,amount_toman,total_toman,paid_toman,remaining_toman,external_ref,status,created_at,updated_at)
VALUES(?,?,?,?,?,?,?,?,?,?)`,
		o.UserTG, o.Quantity, o.Amount, o.Total, o.Paid, o.Remaining, o.External, o.Status, now, now)
	if err != nil {
		return err
	}
	o.ID, err = res.LastInsertId()
	return err
}

func (s *Store) AttachInvoice(ctx context.Context, ref, invoice string, total, remaining int64, status string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE orders SET invoice_id=?,total_toman=?,remaining_toman=?,status=?,updated_at=?
WHERE external_ref=? AND invoice_id IS NULL AND status='created'`,
		invoice, total, remaining, status, time.Now().Unix(), ref)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("order invoice association conflict")
	}
	return nil
}

func (s *Store) GetByExternal(ctx context.Context, ref string) (*Order, error) {
	return scanOrder(s.db.QueryRowContext(ctx, `SELECT id,user_tg_id,quantity,amount_toman,total_toman,paid_toman,remaining_toman,
COALESCE(invoice_id,''),external_ref,status,reason,created_at,updated_at FROM orders WHERE external_ref=?`, ref))
}

func (s *Store) GetByInvoice(ctx context.Context, id string) (*Order, error) {
	return scanOrder(s.db.QueryRowContext(ctx, `SELECT id,user_tg_id,quantity,amount_toman,total_toman,paid_toman,remaining_toman,
COALESCE(invoice_id,''),external_ref,status,reason,created_at,updated_at FROM orders WHERE invoice_id=?`, id))
}

func scanOrder(row *sql.Row) (*Order, error) {
	var o Order
	err := row.Scan(&o.ID, &o.UserTG, &o.Quantity, &o.Amount, &o.Total, &o.Paid, &o.Remaining,
		&o.InvoiceID, &o.External, &o.Status, &o.Reason, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &o, err
}

func (s *Store) ListUser(ctx context.Context, user int64, limit, offset int) ([]*Order, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,user_tg_id,quantity,amount_toman,total_toman,paid_toman,remaining_toman,
COALESCE(invoice_id,''),external_ref,status,reason,created_at,updated_at FROM orders
WHERE user_tg_id=? ORDER BY id DESC LIMIT ? OFFSET ?`, user, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserTG, &o.Quantity, &o.Amount, &o.Total, &o.Paid, &o.Remaining,
			&o.InvoiceID, &o.External, &o.Status, &o.Reason, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &o)
	}
	return out, rows.Err()
}

func (s *Store) LatestOpen(ctx context.Context, user int64) (*Order, error) {
	return scanOrder(s.db.QueryRowContext(ctx, `SELECT id,user_tg_id,quantity,amount_toman,total_toman,paid_toman,remaining_toman,
COALESCE(invoice_id,''),external_ref,status,reason,created_at,updated_at FROM orders
WHERE user_tg_id=? AND invoice_id IS NOT NULL AND status IN ('awaiting_payment','under_review','partial_payment')
ORDER BY id DESC LIMIT 1`, user))
}

func (s *Store) MarkDelivery(ctx context.Context, id string) (bool, error) {
	if id == "" {
		return false, errors.New("missing delivery id")
	}
	res, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO deliveries(delivery_id,received_at) VALUES(?,?)`, id, time.Now().Unix())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *Store) SetStatus(ctx context.Context, invoice, status, reason string, paid, remaining int64) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var old string
	err = tx.QueryRowContext(ctx, `SELECT status FROM orders WHERE invoice_id=?`, invoice).Scan(&old)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if old == "paid" && status != "paid" {
		return false, nil
	}
	if terminal(old) && !terminal(status) {
		return false, nil
	}
	if old == status && paid == 0 && remaining == 0 {
		return false, nil
	}
	_, err = tx.ExecContext(ctx, `UPDATE orders SET status=?,reason=?,paid_toman=CASE WHEN ?>0 THEN ? ELSE paid_toman END,
remaining_toman=CASE WHEN ?>=0 THEN ? ELSE remaining_toman END,updated_at=? WHERE invoice_id=?`,
		status, reason, paid, paid, remaining, remaining, time.Now().Unix(), invoice)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return old != status, nil
}

func terminal(s string) bool {
	return s == "paid" || s == "rejected" || s == "expired" || s == "cancelled"
}

func (s *Store) ClaimNotification(ctx context.Context, key string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO notifications(notification_key,created_at) VALUES(?,?)`, key, time.Now().Unix())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *Store) AddReceipt(ctx context.Context, ref, key string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO receipts(external_ref,receipt_key,status,created_at) VALUES(?,?,?,?)`,
		ref, key, "submitted", time.Now().Unix())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *Store) Pending(ctx context.Context, limit int) ([]*Order, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,user_tg_id,quantity,amount_toman,total_toman,paid_toman,remaining_toman,
COALESCE(invoice_id,''),external_ref,status,reason,created_at,updated_at FROM orders
WHERE invoice_id IS NOT NULL AND status IN ('awaiting_payment','under_review','partial_payment')
ORDER BY updated_at ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserTG, &o.Quantity, &o.Amount, &o.Total, &o.Paid, &o.Remaining,
			&o.InvoiceID, &o.External, &o.Status, &o.Reason, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &o)
	}
	return out, rows.Err()
}

type APIError struct {
	Status int
	Code   string
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("NoaPay HTTP %d %s: %s", e.Status, e.Code, e.Message)
}

type apiEnvelope struct {
	Success   bool            `json:"success"`
	Data      json.RawMessage `json:"data"`
	Error     *string         `json:"error"`
	ErrorCode *string         `json:"error_code"`
	RequestID string          `json:"request_id"`
}

type AmountData struct {
	Currency          string   `json:"currency"`
	BaseToman         float64  `json:"base_toman"`
	UniqueOffsetToman float64  `json:"unique_offset_toman"`
	TotalToman        float64  `json:"total_toman"`
	TotalRial         float64  `json:"total_rial"`
	PaidToman         float64  `json:"paid_toman"`
	RemainingToman    *float64 `json:"remaining_toman"`
	ExactRequired     bool     `json:"exact_amount_required"`
}

type CardData struct {
	Source       string `json:"source"`
	Number       string `json:"number"`
	NumberMasked string `json:"number_masked"`
	Holder       string `json:"holder"`
	Bank         string `json:"bank"`
}

type V2Invoice struct {
	ID            string    `json:"id"`
	ExternalRef   string    `json:"external_ref"`
	Status        string    `json:"status"`
	RawStatus     string    `json:"raw_status"`
	Amount        AmountData `json:"amount"`
	Card          *CardData `json:"card"`
	Validity      struct {
		ExpiresAt        time.Time `json:"expires_at"`
		ExpiresInSeconds int64     `json:"expires_in_seconds"`
	} `json:"validity"`
	CanChangeCard bool      `json:"can_change_card"`
	HostedURL     string    `json:"hosted_url"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type NoaPay struct {
	base   string
	key    string
	secret string
	client *http.Client
}

func newNoaPay(c Config) *NoaPay {
	return &NoaPay{
		base: c.NoaPayBaseURL, key: c.NoaPayAPIKey, secret: c.NoaPaySecret,
		client: &http.Client{Timeout: c.HTTPTimeout},
	}
}

func (n *NoaPay) signature(method, path string, body []byte) (string, string, string, error) {
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := randomHex(16)
	if nonce == "" {
		return "", "", "", errors.New("nonce generation failed")
	}
	sum := sha256.Sum256(body)
	canonical := ts + "\n" + nonce + "\n" + strings.ToUpper(method) + "\n" +
		"/api/v2" + path + "\n" + hex.EncodeToString(sum[:])
	mac := hmac.New(sha256.New, []byte(n.secret))
	_, _ = mac.Write([]byte(canonical))
	return ts, nonce, "v1=" + hex.EncodeToString(mac.Sum(nil)), nil
}

func (n *NoaPay) request(ctx context.Context, method, path string, body, signingBody []byte, contentType, idem string) (*apiEnvelope, error) {
	target := n.base + "/api/v2" + path
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", n.key)
	if !(method == http.MethodGet && path == "") {
		ts, nonce, sig, err := n.signature(method, path, signingBody)
		if err != nil {
			return nil, err
		}
		req.Header.Set("X-Starbot-Timestamp", ts)
		req.Header.Set("X-Starbot-Nonce", nonce)
		req.Header.Set("X-Starbot-Request-Signature", sig)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if idem != "" {
		req.Header.Set("Idempotency-Key", idem)
	}
	resp, err := n.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var out apiEnvelope
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("NoaPay invalid response HTTP %d", resp.StatusCode)
	}
	if resp.StatusCode >= 400 || !out.Success {
		code, msg := "", ""
		if out.ErrorCode != nil {
			code = *out.ErrorCode
		}
		if out.Error != nil {
			msg = *out.Error
		}
		return &out, &APIError{Status: resp.StatusCode, Code: code, Message: msg}
	}
	return &out, nil
}

func (n *NoaPay) call(ctx context.Context, method, path string, body []byte, idem string) (*apiEnvelope, error) {
	var last error
	delay := time.Second
	for attempt := 0; attempt < 4; attempt++ {
		out, err := n.request(ctx, method, path, body, body, "application/json", idem)
		if err == nil {
			return out, nil
		}
		var ae *APIError
		if !errors.As(err, &ae) || (ae.Status != 429 && ae.Status < 500) {
			return out, err
		}
		last = err
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
		delay *= 2
	}
	return nil, last
}

func (n *NoaPay) Capability(ctx context.Context) error {
	_, err := n.request(ctx, http.MethodGet, "", nil, nil, "", "")
	return err
}

func decodeInvoice(data json.RawMessage) (*V2Invoice, error) {
	var out struct {
		Invoice V2Invoice `json:"invoice"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	if out.Invoice.ID == "" {
		return nil, errors.New("NoaPay response has no invoice id")
	}
	return &out.Invoice, nil
}

func (n *NoaPay) CreateInvoice(ctx context.Context, c Config, user int64, qty int64, ref, idem string) (*V2Invoice, error) {
	payload := map[string]any{
		"user_telegram_id": user,
		"quantity":         qty,
		"external_ref":     ref,
		"on_open_invoice":  c.NoaPayOnOpenInvoice,
		"callback_url":     c.NoaPayCallbackURL,
		"card_source":      c.NoaPayCardSource,
		"fee_on_user":      c.NoaPayFeeOnUser,
		"metadata":         ref,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	env, err := n.call(ctx, http.MethodPost, "/invoices", raw, idem)
	if err != nil {
		return nil, err
	}
	return decodeInvoice(env.Data)
}

func (n *NoaPay) GetInvoice(ctx context.Context, id string) (*V2Invoice, error) {
	env, err := n.call(ctx, http.MethodGet, "/invoices/"+url.PathEscape(id), nil, "")
	if err != nil {
		return nil, err
	}
	return decodeInvoice(env.Data)
}

func (n *NoaPay) CancelInvoice(ctx context.Context, id string) error {
	_, err := n.call(ctx, http.MethodPost, "/invoices/"+url.PathEscape(id)+"/cancel", []byte("{}"), "")
	return err
}

func (n *NoaPay) UploadReceipt(ctx context.Context, id string, data []byte, contentType, idem string) (*V2Invoice, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("receipt", "receipt"+extensionForMIME(contentType))
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	env, err := n.request(ctx, http.MethodPost, "/invoices/"+url.PathEscape(id)+"/receipt",
		body.Bytes(), []byte{}, writer.FormDataContentType(), idem)
	if err != nil {
		return nil, err
	}
	return decodeInvoice(env.Data)
}

func extensionForMIME(v string) string {
	switch v {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ".jpg"
	}
}

var webhookSignaturePattern = regexp.MustCompile(`^t=(\d{10}),v1=([a-f0-9]{64})$`)

func verifyNoaPayWebhook(raw []byte, header, secret string, now int64) bool {
	m := webhookSignaturePattern.FindStringSubmatch(header)
	if m == nil || secret == "" {
		return false
	}
	ts, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil || now-ts > 300 || ts-now > 300 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(m[1] + "."))
	_, _ = mac.Write(raw)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(m[2]))
}

type NoaPayEvent struct {
	Event       string          `json:"event"`
	InvoiceID   string          `json:"invoice_token"`
	Status      string          `json:"status"`
	TotalToman  json.RawMessage `json:"total_toman"`
	PaidToman   json.RawMessage `json:"paid_toman"`
	Remaining   json.RawMessage `json:"remaining_toman"`
	ExternalRef string          `json:"external_ref"`
	APIVersion  int             `json:"api_version"`
	Reason      string          `json:"reason"`
	Metadata    json.RawMessage `json:"metadata"`
}

func rawNumber(v json.RawMessage) (int64, bool) {
	if len(v) == 0 || string(v) == "null" {
		return 0, false
	}
	var f float64
	if err := json.Unmarshal(v, &f); err == nil {
		return int64(math.Round(f)), true
	}
	var s string
	if err := json.Unmarshal(v, &s); err == nil {
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err == nil {
			return int64(math.Round(f)), true
		}
	}
	return 0, false
}

type App struct {
	cfg    Config
	bot    *telego.Bot
	store  *Store
	noapay *NoaPay
	mu     sync.Mutex
}

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC | log.Lmicroseconds)
	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	store, err := openStore(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer store.db.Close()

	bot, err := telego.NewBot(cfg.TelegramToken)
	if err != nil {
		log.Fatal(err)
	}
	app := &App{cfg: cfg, bot: bot, store: store, noapay: newNoaPay(cfg)}

	checkCtx, checkCancel := context.WithTimeout(ctx, cfg.RequestTimeout)
	err = app.noapay.Capability(checkCtx)
	checkCancel()
	if err != nil {
		log.Fatalf("NoaPay capability check failed: %v", err)
	}

	go app.reconcileLoop(ctx)

	if err := app.runHTTP(ctx); err != nil {
		log.Fatal(err)
	}
}

func (a *App) runHTTP(ctx context.Context) error {
	mux := http.NewServeMux()
	updates := make(chan telego.Update, 256)
	var handler *th.BotHandler
	var err error

	mux.HandleFunc(a.cfg.NoaPayWebhookPath, a.handleNoaPayWebhook)
	mux.HandleFunc(a.cfg.HealthPath, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "ok")
	})

	if a.cfg.BotMode == "webhook" {
		handler, err = th.NewBotHandler(a.bot, updates)
		if err != nil {
			return err
		}
		a.registerHandlers(handler)
		mux.HandleFunc(a.cfg.TelegramWebhookPath, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			if !hmac.Equal([]byte(r.Header.Get("X-Telegram-Bot-Api-Secret-Token")), []byte(a.cfg.TelegramSecret)) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "invalid body", http.StatusBadRequest)
				return
			}
			var update telego.Update
			if err := json.Unmarshal(raw, &update); err != nil {
				http.Error(w, "invalid update", http.StatusBadRequest)
				return
			}
			select {
			case updates <- update:
				w.WriteHeader(http.StatusOK)
			default:
				http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
			}
		})
		go func() {
			if err := handler.StartWithContext(ctx); err != nil && ctx.Err() == nil {
				log.Printf("telegram handler: %v", err)
			}
		}()
		if err := a.bot.DeleteWebhook(ctx, &telego.DeleteWebhookParams{DropPendingUpdates: false}); err != nil {
			log.Printf("delete previous webhook: %v", err)
		}
		hookURL := a.cfg.PublicURL + a.cfg.TelegramWebhookPath
		if err := a.bot.SetWebhook(ctx, &telego.SetWebhookParams{
			URL: hookURL, SecretToken: a.cfg.TelegramSecret, MaxConnections: 40,
			AllowedUpdates: []string{"message", "callback_query"},
		}); err != nil {
			return err
		}
	} else {
		if err := a.bot.DeleteWebhook(ctx, &telego.DeleteWebhookParams{DropPendingUpdates: false}); err != nil {
			log.Printf("delete webhook: %v", err)
		}
		go a.runPolling(ctx)
	}

	server := &http.Server{
		Addr:              a.cfg.HTTPAddr,
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Printf("HTTP server listening on %s", a.cfg.HTTPAddr)
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
		if a.cfg.BotMode == "webhook" {
			_ = a.bot.DeleteWebhook(context.Background(), &telego.DeleteWebhookParams{DropPendingUpdates: false})
		}
		return nil
	case err := <-errCh:
		return err
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (a *App) runPolling(ctx context.Context) {
	for ctx.Err() == nil {
		updates, err := a.bot.UpdatesViaLongPolling(ctx, &telego.GetUpdatesParams{Timeout: 30})
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("polling updates: %v", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
			}
			continue
		}
		handler, err := th.NewBotHandler(a.bot, updates)
		if err != nil {
			log.Printf("handler init: %v", err)
			return
		}
		a.registerHandlers(handler)
		if err := handler.StartWithContext(ctx); err != nil && ctx.Err() == nil {
			log.Printf("handler stopped: %v", err)
		}
	}
}

func (a *App) registerHandlers(h *th.BotHandler) {
	h.Handle(func(ctx *th.Context, u telego.Update) error {
		if u.Message == nil {
			return nil
		}
		return a.handleMessage(ctx, u.Message)
	}, th.AnyMessage())
	h.Handle(func(ctx *th.Context, u telego.Update) error {
		if u.CallbackQuery == nil {
			return nil
		}
		return a.handleCallback(ctx, u.CallbackQuery)
	}, th.AnyCallbackQuery())
}

func (a *App) handleMessage(ctx *th.Context, m *telego.Message) error {
	if m == nil || m.From == nil || m.Chat.Type != "private" {
		return nil
	}
	userID, chatID := m.From.ID, m.Chat.ID
	text := strings.TrimSpace(m.Text)

	switch {
	case text == "/start" || text == "/help":
		return a.sendWelcome(chatID, m.From)
	case text == "/order" || text == "🛒 خرید":
		return a.askQuantity(chatID)
	case text == "/status":
		return a.sendStatus(chatID, userID, 0)
	case strings.HasPrefix(text, "/status "):
		return a.sendStatus(chatID, userID, 0)
	case text == "/cancel":
		return a.cancelLatest(chatID, userID)
	case text == "/admin" && a.isAdmin(userID):
		return a.sendAdminMenu(chatID)
	case text == "/stats" && a.isAdmin(userID):
		return a.sendAdminStats(chatID)
	case m.Photo != nil:
		return a.handleReceiptPhoto(ctx, chatID, userID, m.Photo)
	case m.Document != nil:
		if strings.HasPrefix(strings.ToLower(m.Document.MimeType), "image/") {
			return a.handleReceiptDocument(chatID, userID, m.Document)
		}
		return a.reply(chatID, "فقط فایل تصویری رسید پذیرفته می‌شود.")
	}
	return nil
}

func (a *App) sendWelcome(chatID int64, user *telego.User) error {
	welcome := a.cfg.WelcomeText
	if welcome == "" {
		welcome = fmt.Sprintf("سلام %s 👋\n\nبه %s خوش آمدید.\n\nبرای مشاهده محصولات و ثبت سفارش از دکمه خرید استفاده کنید.", htmlEscape(user.FirstName), htmlEscape(a.cfg.StoreName))
	}
	welcome = a.render(welcome, user)
	kb := tu.InlineKeyboard(
		tu.InlineKeyboardRow(tu.InlineKeyboardButton("🛒 خرید").WithCallbackData("buy")),
		tu.InlineKeyboardRow(tu.InlineKeyboardButton("📋 سفارش‌های من").WithCallbackData("myorders")),
	)
	_, err := a.bot.SendMessage(context.Background(), tu.Message(tu.ID(chatID), welcome).WithReplyMarkup(kb))
	return err
}

func (a *App) askQuantity(chatID int64) error {
	var rows [][]telego.InlineKeyboardButton
	var row []telego.InlineKeyboardButton
	for i, q := range a.cfg.QuantityOptions {
		if q < a.cfg.MinQuantity || q > a.cfg.MaxQuantity {
			continue
		}
		total, ok := safeMultiply(q, a.cfg.UnitPrice)
		if !ok {
			continue
		}
		row = append(row, tu.InlineKeyboardButton(fmt.Sprintf("%d عدد · %s", q, formatMoney(total))).WithCallbackData(fmt.Sprintf("qty:%d", q)))
		if len(row) == 2 {
			rows = append(rows, row)
			row = nil
		}
		if i == len(a.cfg.QuantityOptions)-1 && len(row) > 0 {
			rows = append(rows, row)
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return a.reply(chatID, "در حال حاضر امکان ثبت سفارش وجود ندارد.")
	}
	msg := fmt.Sprintf("تعداد %s را انتخاب کنید.\nقیمت هر واحد: %s", a.cfg.ProductName, formatMoney(a.cfg.UnitPrice))
	if a.cfg.ProductDescription != "" {
		msg += "\n\n" + a.cfg.ProductDescription
	}
	_, err := a.bot.SendMessage(context.Background(), tu.Message(tu.ID(chatID), msg).WithReplyMarkup(&telego.InlineKeyboardMarkup{InlineKeyboard: rows}))
	return err
}

func (a *App) handleCallback(ctx *th.Context, cb *telego.CallbackQuery) error {
	if cb == nil {
		return nil
	}
	_, _ = a.bot.AnswerCallbackQuery(context.Background(), &telego.AnswerCallbackQueryParams{CallbackQueryID: cb.ID})
	if cb.Message == nil || cb.Message.GetChat() == nil || cb.Message.GetChat().Type != "private" {
		return nil
	}
	chatID := cb.Message.GetChat().ID
	userID := cb.From.ID
	data := cb.Data

	switch {
	case data == "buy":
		return a.askQuantity(chatID)
	case data == "myorders":
		return a.sendStatus(chatID, userID, 0)
	case strings.HasPrefix(data, "qty:"):
		qty, err := strconv.ParseInt(strings.TrimPrefix(data, "qty:"), 10, 64)
		if err != nil || qty < a.cfg.MinQuantity || qty > a.cfg.MaxQuantity {
			return a.reply(chatID, "تعداد انتخاب‌شده معتبر نیست.")
		}
		return a.startOrder(ctx.Context(), chatID, userID, qty)
	case strings.HasPrefix(data, "pay:"):
		return a.reissuePayment(chatID, userID, strings.TrimPrefix(data, "pay:"))
	case strings.HasPrefix(data, "cancel:"):
		return a.cancelOrder(chatID, userID, strings.TrimPrefix(data, "cancel:"))
	case data == "admin:stats" && a.isAdmin(userID):
		return a.sendAdminStats(chatID)
	case data == "admin:orders" && a.isAdmin(userID):
		return a.sendRecentOrders(chatID)
	}
	return nil
}

func safeMultiply(a, b int64) (int64, bool) {
	if a <= 0 || b <= 0 || a > math.MaxInt64/b {
		return 0, false
	}
	return a * b, true
}

func (a *App) startOrder(ctx context.Context, chatID, userID, qty int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	amount, ok := safeMultiply(qty, a.cfg.UnitPrice)
	if !ok {
		return a.reply(chatID, "مبلغ سفارش معتبر نیست.")
	}
	ref := fmt.Sprintf("ord-%d-%s", userID, randomHex(12))
	order := &Order{
		UserTG: userID, Quantity: qty, Amount: amount, Total: amount,
		External: ref, Status: "created",
	}
	if err := a.store.CreateOrder(ctx, order); err != nil {
		log.Printf("create order: %v", err)
		return a.reply(chatID, "ثبت سفارش انجام نشد. لطفاً دوباره تلاش کنید.")
	}

	reqCtx, cancel := context.WithTimeout(ctx, a.cfg.RequestTimeout)
	defer cancel()
	invoice, err := a.noapay.CreateInvoice(reqCtx, a.cfg, userID, qty, ref, "invoice:"+ref)
	if err != nil {
		log.Printf("create invoice %s: %v", ref, err)
		return a.reply(chatID, explainNoaPay(err, a.cfg.UnitPrice))
	}
	if invoice.ExternalRef != "" && invoice.ExternalRef != ref {
		log.Printf("external ref mismatch: local=%s remote=%s", ref, invoice.ExternalRef)
		return a.reply(chatID, "پاسخ درگاه با سفارش مطابقت ندارد. سفارش برای بررسی مدیر ثبت شد.")
	}
	total := int64(math.Round(invoice.Amount.TotalToman))
	remaining := int64(0)
	if invoice.Amount.RemainingToman != nil {
		remaining = int64(math.Round(*invoice.Amount.RemainingToman))
	}
	if err := a.store.AttachInvoice(ctx, ref, invoice.ID, total, remaining, normalizeStatus(invoice.Status)); err != nil {
		log.Printf("attach invoice: %v", err)
		return a.reply(chatID, "فاکتور ساخته شد اما ثبت داخلی آن کامل نشد. لطفاً با پشتیبانی تماس بگیرید.")
	}
	order.InvoiceID, order.Total, order.Remaining, order.Status = invoice.ID, total, remaining, normalizeStatus(invoice.Status)
	return a.sendInvoice(chatID, order, invoice)
}

func (a *App) sendInvoice(chatID int64, order *Order, inv *V2Invoice) error {
	var b strings.Builder
	b.WriteString("🧾 <b>فاکتور پرداخت</b>\n\n")
	b.WriteString(fmt.Sprintf("شناسه سفارش: <code>%s</code>\n", htmlEscape(order.External)))
	b.WriteString(fmt.Sprintf("محصول: %s\n", htmlEscape(a.cfg.ProductName)))
	b.WriteString(fmt.Sprintf("تعداد: %d\n", order.Quantity))
	b.WriteString(fmt.Sprintf("مبلغ پایه: %s\n", formatMoney(order.Amount)))
	b.WriteString(fmt.Sprintf("<b>مبلغ قابل پرداخت: %s</b>\n", formatMoney(order.Total)))
	if inv.Amount.ExactRequired {
		b.WriteString("مبلغ را دقیقاً مطابق فاکتور واریز کنید.\n")
	}
	if inv.Card != nil {
		card := inv.Card.Number
		if card == "" {
			card = inv.Card.NumberMasked
		}
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("شماره کارت: <code>%s</code>\n", htmlEscape(card)))
		b.WriteString(fmt.Sprintf("بانک: %s\n", htmlEscape(inv.Card.Bank)))
		b.WriteString(fmt.Sprintf("به نام: %s\n", htmlEscape(inv.Card.Holder)))
	}
	if !inv.Validity.ExpiresAt.IsZero() {
		b.WriteString(fmt.Sprintf("\nاعتبار تا: %s\n", inv.Validity.ExpiresAt.Local().Format("2006-01-02 15:04")))
	}
	if a.cfg.PaymentText != "" {
		b.WriteString("\n" + htmlEscape(a.cfg.PaymentText))
	} else {
		b.WriteString("\nپس از واریز، تصویر رسید را همین‌جا ارسال کنید.")
	}
	if a.cfg.FooterText != "" {
		b.WriteString("\n\n" + htmlEscape(a.cfg.FooterText))
	}
	var rows [][]telego.InlineKeyboardButton
	if inv.HostedURL != "" {
		rows = append(rows, []telego.InlineKeyboardButton{tu.InlineKeyboardButton("🌐 صفحه پرداخت").WithURL(inv.HostedURL)})
	}
	rows = append(rows, []telego.InlineKeyboardButton{tu.InlineKeyboardButton("♻️ دریافت مجدد فاکتور").WithCallbackData("pay:" + order.External)})
	rows = append(rows, []telego.InlineKeyboardButton{tu.InlineKeyboardButton("🚫 لغو سفارش").WithCallbackData("cancel:" + order.External)})
	_, err := a.bot.SendMessage(context.Background(), tu.Message(tu.ID(chatID), b.String()).
		WithParseMode(telego.ModeHTML).
		WithReplyMarkup(&telego.InlineKeyboardMarkup{InlineKeyboard: rows}))
	return err
}

func (a *App) reissuePayment(chatID, userID int64, ref string) error {
	order, err := a.store.GetByExternal(context.Background(), ref)
	if err != nil || order == nil || order.UserTG != userID {
		return a.reply(chatID, "سفارش موردنظر پیدا نشد.")
	}
	if order.InvoiceID == "" {
		return a.reply(chatID, "فاکتور این سفارش هنوز ایجاد نشده است.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.RequestTimeout)
	defer cancel()
	inv, err := a.noapay.GetInvoice(ctx, order.InvoiceID)
	if err != nil {
		return a.reply(chatID, explainNoaPay(err, a.cfg.UnitPrice))
	}
	if inv.ExternalRef != "" && inv.ExternalRef != order.External {
		return a.reply(chatID, "اطلاعات فاکتور با سفارش مطابقت ندارد.")
	}
	return a.sendInvoice(chatID, order, inv)
}

func (a *App) sendStatus(chatID, userID int64, offset int) error {
	orders, err := a.store.ListUser(context.Background(), userID, a.cfg.MaxOrdersPerPage, offset)
	if err != nil {
		log.Printf("list orders: %v", err)
		return a.reply(chatID, "خطا در دریافت سفارش‌ها.")
	}
	if len(orders) == 0 {
		return a.reply(chatID, "هنوز سفارشی ثبت نکرده‌اید.")
	}
	var b strings.Builder
	b.WriteString("<b>📋 سفارش‌های شما</b>\n\n")
	for _, o := range orders {
		b.WriteString(fmt.Sprintf("• <code>%s</code>\n", htmlEscape(o.External)))
		b.WriteString(fmt.Sprintf("مبلغ: %s\nوضعیت: <b>%s</b>\n", formatMoney(o.Total), statusFa(o.Status)))
		if o.Status == "partial_payment" {
			b.WriteString(fmt.Sprintf("پرداخت‌شده: %s\nباقی‌مانده: %s\n", formatMoney(o.Paid), formatMoney(o.Remaining)))
		}
		if o.Reason != "" {
			b.WriteString("توضیح: " + htmlEscape(o.Reason) + "\n")
		}
		b.WriteString("\n")
	}
	_, err = a.bot.SendMessage(context.Background(), tu.Message(tu.ID(chatID), b.String()).WithParseMode(telego.ModeHTML))
	return err
}

func (a *App) cancelLatest(chatID, userID int64) error {
	order, err := a.store.LatestOpen(context.Background(), userID)
	if err != nil || order == nil {
		return a.reply(chatID, "سفارش فعالی برای لغو وجود ندارد.")
	}
	return a.cancelOrder(chatID, userID, order.External)
}

func (a *App) cancelOrder(chatID, userID int64, ref string) error {
	order, err := a.store.GetByExternal(context.Background(), ref)
	if err != nil || order == nil || order.UserTG != userID {
		return a.reply(chatID, "سفارش پیدا نشد.")
	}
	if order.InvoiceID == "" || terminal(order.Status) {
		return a.reply(chatID, "این سفارش قابل لغو نیست.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.RequestTimeout)
	defer cancel()
	if err := a.noapay.CancelInvoice(ctx, order.InvoiceID); err != nil {
		return a.reply(chatID, explainNoaPay(err, a.cfg.UnitPrice))
	}
	_, _ = a.store.SetStatus(ctx, order.InvoiceID, "cancelled", "cancelled by customer", 0, 0)
	return a.reply(chatID, "درخواست لغو فاکتور ثبت شد.")
}

func (a *App) handleReceiptPhoto(ctx *th.Context, chatID, userID int64, photos []telego.PhotoSize) error {
	if len(photos) == 0 {
		return a.reply(chatID, "تصویر رسید معتبر نیست.")
	}
	largest := photos[0]
	for _, p := range photos[1:] {
		if p.FileSize > largest.FileSize {
			largest = p
		}
	}
	if largest.FileSize > a.cfg.MaxReceiptBytes {
		return a.reply(chatID, "حجم تصویر بیش از حد مجاز است.")
	}
	return a.uploadReceipt(chatID, userID, largest.FileID, "")
}

func (a *App) handleReceiptDocument(chatID, userID int64, doc *telego.Document) error {
	if doc == nil || doc.FileID == "" || doc.FileSize > a.cfg.MaxReceiptBytes {
		return a.reply(chatID, "فایل رسید نامعتبر یا بیش از حد مجاز است.")
	}
	return a.uploadReceipt(chatID, userID, doc.FileID, doc.MimeType)
}

func (a *App) uploadReceipt(chatID, userID int64, fileID, declaredMIME string) error {
	order, err := a.store.LatestOpen(context.Background(), userID)
	if err != nil || order == nil || order.InvoiceID == "" {
		return a.reply(chatID, "سفارش فعالی برای ارسال رسید پیدا نشد.")
	}
	file, err := a.bot.GetFile(context.Background(), &telego.GetFileParams{FileID: fileID})
	if err != nil {
		log.Printf("telegram get file: %v", err)
		return a.reply(chatID, "دریافت فایل از تلگرام ناموفق بود.")
	}
	if file.FileSize > a.cfg.MaxReceiptBytes {
		return a.reply(chatID, "حجم رسید بیش از حد مجاز است.")
	}
	rc, err := a.bot.DownloadFileWithContext(context.Background(), file)
	if err != nil {
		log.Printf("telegram download: %v", err)
		return a.reply(chatID, "دانلود رسید ناموفق بود.")
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, a.cfg.MaxReceiptBytes+1))
	if err != nil || int64(len(data)) > a.cfg.MaxReceiptBytes {
		return a.reply(chatID, "فایل رسید معتبر نیست یا حجم آن زیاد است.")
	}
	contentType := http.DetectContentType(data)
	if declaredMIME != "" && !strings.HasPrefix(strings.ToLower(declaredMIME), "image/") {
		return a.reply(chatID, "فقط فایل تصویری پذیرفته می‌شود.")
	}
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return a.reply(chatID, "فرمت تصویر باید JPEG، PNG یا WebP باشد.")
	}
	ext := strings.ToLower(filepath.Ext(file.FilePath))
	if ext != "" {
		if detected := mime.TypeByExtension(ext); detected != "" && !strings.HasPrefix(detected, "image/") {
			return a.reply(chatID, "نوع فایل معتبر نیست.")
		}
	}
	key := "receipt:" + order.External + ":" + randomHex(12)
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.RequestTimeout)
	defer cancel()
	inv, err := a.noapay.UploadReceipt(ctx, order.InvoiceID, data, contentType, key)
	if err != nil {
		log.Printf("receipt upload %s: %v", order.External, err)
		return a.reply(chatID, explainNoaPay(err, a.cfg.UnitPrice))
	}
	if inv.ExternalRef != "" && inv.ExternalRef != order.External {
		return a.reply(chatID, "فاکتور دریافتی با سفارش شما مطابقت ندارد.")
	}
	_, _ = a.store.AddReceipt(ctx, order.External, key)
	status := normalizeStatus(inv.Status)
	if status == "awaiting_payment" {
		status = "under_review"
	}
	paid := int64(math.Round(inv.Amount.PaidToman))
	remaining := int64(-1)
	if inv.Amount.RemainingToman != nil {
		remaining = int64(math.Round(*inv.Amount.RemainingToman))
	}
	_, _ = a.store.SetStatus(ctx, order.InvoiceID, status, "", paid, remaining)
	if status == "partial_payment" {
		return a.reply(chatID, fmt.Sprintf("رسید دریافت شد.\nمبلغ پرداخت‌شده: %s\nمبلغ باقی‌مانده: %s", formatMoney(paid), formatMoney(remaining)))
	}
	if a.cfg.ReceiptText != "" {
		return a.reply(chatID, a.cfg.ReceiptText)
	}
	return a.reply(chatID, "✅ رسید شما دریافت شد و در حال بررسی است. نتیجه پس از تأیید اعلام می‌شود.")
}

func (a *App) handleNoaPayWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, a.cfg.MaxWebhookBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if !verifyNoaPayWebhook(raw, r.Header.Get("X-Starbot-Signature-V2"), a.cfg.NoaPaySecret, time.Now().Unix()) {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}
	var event NoaPayEvent
	if err := json.Unmarshal(raw, &event); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	if event.Event == "ping" {
		w.WriteHeader(http.StatusOK)
		return
	}
	delivery := r.Header.Get("X-Starbot-Delivery")
	if delivery == "" {
		http.Error(w, "missing delivery id", http.StatusBadRequest)
		return
	}
	fresh, err := a.store.MarkDelivery(r.Context(), delivery)
	if err != nil {
		log.Printf("delivery persistence: %v", err)
		http.Error(w, "temporary storage error", http.StatusInternalServerError)
		return
	}
	if !fresh {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err := a.applyEvent(r.Context(), &event); err != nil {
		log.Printf("apply webhook event: %v", err)
		http.Error(w, "event processing failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (a *App) applyEvent(ctx context.Context, event *NoaPayEvent) error {
	if event == nil {
		return errors.New("nil event")
	}
	order, err := a.store.GetByInvoice(ctx, event.InvoiceID)
	if err != nil {
		return err
	}
	if order == nil && event.ExternalRef != "" {
		order, err = a.store.GetByExternal(ctx, event.ExternalRef)
		if err != nil {
			return err
		}
	}
	if order == nil {
		return fmt.Errorf("unknown invoice %s", event.InvoiceID)
	}
	if event.ExternalRef != "" && event.ExternalRef != order.External {
		return errors.New("external reference mismatch")
	}
	if event.InvoiceID != "" && order.InvoiceID != "" && event.InvoiceID != order.InvoiceID {
		return errors.New("invoice id mismatch")
	}
	if event.APIVersion != 0 && event.APIVersion != 2 {
		return errors.New("unsupported webhook api version")
	}
	if total, ok := rawNumber(event.TotalToman); ok && order.Total > 0 && total != order.Total {
		return fmt.Errorf("invoice amount mismatch: got=%d expected=%d", total, order.Total)
	}
	status := ""
	switch event.Event {
	case "invoice.confirmed", "invoice.completed":
		status = "paid"
	case "invoice.rejected":
		status = "rejected"
	case "invoice.expired":
		status = "expired"
	case "invoice.cancelled":
		status = "cancelled"
	case "order.receipt_sent":
		status = "under_review"
	case "order.partial_payment":
		status = "partial_payment"
	default:
		return nil
	}
	paid, _ := rawNumber(event.PaidToman)
	remaining, hasRemaining := rawNumber(event.Remaining)
	if !hasRemaining {
		remaining = -1
	}
	changed, err := a.store.SetStatus(ctx, order.InvoiceID, status, event.Reason, paid, remaining)
	if err != nil {
		return err
	}
	if changed {
		go a.notifyUser(order, status, event.Reason)
		if status == "paid" {
			go a.fulfillOrder(order)
		}
	}
	return nil
}

func (a *App) notifyUser(order *Order, status, reason string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	key := order.External + ":" + status
	ok, err := a.store.ClaimNotification(ctx, key)
	if err != nil || !ok {
		return
	}
	var msg string
	switch status {
	case "paid":
		msg = a.cfg.SuccessText
		if msg == "" {
			msg = fmt.Sprintf("✅ پرداخت سفارش شما تأیید شد.\nشناسه: %s\nمبلغ: %s", order.External, formatMoney(order.Total))
		}
	case "under_review":
		msg = "📤 رسید شما دریافت شد و در حال بررسی است."
	case "rejected":
		msg = "❌ رسید پرداخت رد شد.\nدلیل: " + reasonOr(reason, "نامشخص")
	case "expired":
		msg = "⏰ فاکتور پرداخت منقضی شد."
	case "cancelled":
		msg = "🚫 فاکتور پرداخت لغو شد."
	case "partial_payment":
		msg = fmt.Sprintf("💸 پرداخت ناقص ثبت شد.\nمبلغ پرداخت‌شده: %s\nمبلغ باقی‌مانده: %s", formatMoney(order.Paid), formatMoney(order.Remaining))
	default:
		return
	}
	_, err = a.bot.SendMessage(ctx, tu.Message(tu.ID(order.UserTG), msg))
	if err != nil {
		log.Printf("notify user %d: %v", order.UserTG, err)
	}
}

func (a *App) fulfillOrder(order *Order) {
	if order == nil {
		return
	}
	log.Printf("order paid: ref=%s user=%d qty=%d", order.External, order.UserTG, order.Quantity)
}

func (a *App) reconcileLoop(ctx context.Context) {
	ticker := time.NewTicker(a.cfg.ReconcileInterval)
	defer ticker.Stop()
	a.reconcileOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.reconcileOnce(ctx)
		}
	}
}

func (a *App) reconcileOnce(ctx context.Context) {
	orders, err := a.store.Pending(ctx, 100)
	if err != nil {
		log.Printf("reconcile query: %v", err)
		return
	}
	for _, order := range orders {
		if ctx.Err() != nil {
			return
		}
		reqCtx, cancel := context.WithTimeout(ctx, a.cfg.RequestTimeout)
		inv, err := a.noapay.GetInvoice(reqCtx, order.InvoiceID)
		cancel()
		if err != nil {
			log.Printf("reconcile invoice %s: %v", order.InvoiceID, err)
			continue
		}
		if inv.ExternalRef != "" && inv.ExternalRef != order.External {
			log.Printf("reconcile external ref mismatch: %s", order.External)
			continue
		}
		total := int64(math.Round(inv.Amount.TotalToman))
		if order.Total > 0 && total > 0 && total != order.Total {
			log.Printf("reconcile amount mismatch: %s", order.External)
			continue
		}
		status := normalizeStatus(inv.Status)
		if status == "" || status == order.Status {
			continue
		}
		paid := int64(math.Round(inv.Amount.PaidToman))
		remaining := int64(-1)
		if inv.Amount.RemainingToman != nil {
			remaining = int64(math.Round(*inv.Amount.RemainingToman))
		}
		changed, err := a.store.SetStatus(ctx, order.InvoiceID, status, "", paid, remaining)
		if err != nil {
			log.Printf("reconcile update: %v", err)
			continue
		}
		if changed {
			go a.notifyUser(order, status, "")
			if status == "paid" {
				go a.fulfillOrder(order)
			}
		}
	}
}

func normalizeStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "awaiting_payment", "created":
		return "awaiting_payment"
	case "under_review":
		return "under_review"
	case "paid", "confirmed", "completed":
		return "paid"
	case "rejected":
		return "rejected"
	case "expired":
		return "expired"
	case "cancelled", "canceled":
		return "cancelled"
	case "partial_payment":
		return "partial_payment"
	default:
		return ""
	}
}

func (a *App) sendAdminMenu(chatID int64) error {
	kb := tu.InlineKeyboard(
		tu.InlineKeyboardRow(tu.InlineKeyboardButton("📊 آمار").WithCallbackData("admin:stats")),
		tu.InlineKeyboardRow(tu.InlineKeyboardButton("🧾 سفارش‌های اخیر").WithCallbackData("admin:orders")),
	)
	_, err := a.bot.SendMessage(context.Background(), tu.Message(tu.ID(chatID), "پنل مدیریت").WithReplyMarkup(kb))
	return err
}

func (a *App) sendAdminStats(chatID int64) error {
	var total, paid, pending, rejected int64
	queries := []struct {
		status string
		target *int64
	}{
		{"", &total}, {"paid", &paid}, {"pending", &pending}, {"rejected", &rejected},
	}
	for _, q := range queries {
		var err error
		if q.status == "" {
			err = a.store.db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(q.target)
		} else if q.status == "pending" {
			err = a.store.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE status IN ('created','awaiting_payment','under_review','partial_payment')`).Scan(q.target)
		} else {
			err = a.store.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE status=?`, q.status).Scan(q.target)
		}
		if err != nil {
			return a.reply(chatID, "خطا در دریافت آمار.")
		}
	}
	var revenue int64
	_ = a.store.db.QueryRow(`SELECT COALESCE(SUM(total_toman),0) FROM orders WHERE status='paid'`).Scan(&revenue)
	msg := fmt.Sprintf("📊 آمار فروشگاه\n\nکل سفارش‌ها: %d\nپرداخت‌شده: %d\nدر انتظار: %d\nردشده: %d\nمجموع فروش تأییدشده: %s",
		total, paid, pending, rejected, formatMoney(revenue))
	return a.reply(chatID, msg)
}

func (a *App) sendRecentOrders(chatID int64) error {
	rows, err := a.store.db.Query(`SELECT external_ref,user_tg_id,total_toman,status FROM orders ORDER BY id DESC LIMIT 15`)
	if err != nil {
		return a.reply(chatID, "خطا در دریافت سفارش‌ها.")
	}
	defer rows.Close()
	var b strings.Builder
	b.WriteString("🧾 سفارش‌های اخیر\n\n")
	for rows.Next() {
		var ref, status string
		var user, amount int64
		if err := rows.Scan(&ref, &user, &amount, &status); err != nil {
			continue
		}
		b.WriteString(fmt.Sprintf("%s · %d · %s · %s\n", ref, user, formatMoney(amount), statusFa(status)))
	}
	return a.reply(chatID, b.String())
}

func (a *App) isAdmin(id int64) bool {
	return a.cfg.AdminIDs[id]
}

func (a *App) reply(chatID int64, text string) error {
	_, err := a.bot.SendMessage(context.Background(), tu.Message(tu.ID(chatID), text))
	return err
}

func (a *App) render(text string, user *telego.User) string {
	replacer := strings.NewReplacer(
		"{bot_name}", a.cfg.BotName,
		"{store_name}", a.cfg.StoreName,
		"{product_name}", a.cfg.ProductName,
		"{first_name}", user.FirstName,
		"{username}", user.Username,
		"{user_id}", strconv.FormatInt(user.ID, 10),
		"{support}", a.cfg.SupportUsername,
	)
	return replacer.Replace(text)
}

func htmlEscape(v string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
	return r.Replace(v)
}

func formatMoney(v int64) string {
	s := strconv.FormatInt(v, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteRune(',')
		}
		b.WriteRune(r)
	}
	return b.String() + " تومان"
}

func reasonOr(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func statusFa(status string) string {
	switch status {
	case "created":
		return "ایجاد شده"
	case "awaiting_payment":
		return "در انتظار پرداخت"
	case "under_review":
		return "در حال بررسی"
	case "paid":
		return "پرداخت‌شده"
	case "rejected":
		return "ردشده"
	case "expired":
		return "منقضی‌شده"
	case "cancelled":
		return "لغوشده"
	case "partial_payment":
		return "پرداخت ناقص"
	default:
		return status
	}
}

func explainNoaPay(err error, unit int64) string {
	var ae *APIError
	if errors.As(err, &ae) {
		switch ae.Code {
		case "INVALID_API_KEY", "API_KEY_DISABLED":
			return "کلید API نامعتبر یا غیرفعال است."
		case "API_KEY_PENDING_APPROVAL", "API_KEY_REJECTED", "API_BLOCKED":
			return "کلید API در انتظار تأیید یا مسدود است."
		case "CUSTOM_GATEWAY_DISABLED":
			return "درگاه سفارشی برای این کلید فعال نیست."
		case "PLATFORM_CARD_NOT_ALLOWED":
			return "این کلید اجازه استفاده از کارت پلتفرم را ندارد."
		case "OPEN_INVOICE_EXISTS":
			return "برای این حساب یک فاکتور باز وجود دارد."
		case "RATE_LIMIT_EXCEEDED":
			return "تعداد درخواست‌ها بیش از حد مجاز است. کمی بعد تلاش کنید."
		case "NO_CARDS_AVAILABLE", "NO_OWNER_CARDS", "OWNER_CARDS_PENDING":
			return "کارت دریافت‌کننده در دسترس نیست."
		case "INVALID_AMOUNT", "INVALID_QUANTITY":
			return fmt.Sprintf("مبلغ یا تعداد نامعتبر است. قیمت واحد %s است.", formatMoney(unit))
		case "BOT_OFFLINE":
			return "ربات در حال حاضر امکان ثبت سفارش ندارد."
		case "SIGNING_SECRET_MISSING", "SIGNATURE_REQUIRED", "INVALID_SIGNATURE":
			return "خطای امنیتی در ارتباط با درگاه رخ داده است."
		case "INVOICE_EXPIRED":
			return "فاکتور منقضی شده است."
		case "INVOICE_ALREADY_PROCESSED":
			return "این فاکتور قبلاً پردازش شده است."
		case "FILE_TOO_LARGE", "INVALID_FILE", "NO_FILE":
			return "فایل رسید نامعتبر یا بیش از حد مجاز است."
		case "IDEMPOTENCY_CONFLICT":
			return "درخواست تکراری با اطلاعات متفاوت شناسایی شد."
		case "NONCE_REPLAYED":
			return "درخواست امنیتی تکراری شناسایی شد. دوباره تلاش کنید."
		}
		return "خطای درگاه پرداخت: " + ae.Code
	}
	return "ارتباط با درگاه پرداخت برقرار نشد. کمی بعد تلاش کنید."
}

var _ net.Addr
