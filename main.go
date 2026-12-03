package main

// NoaPay + Telego single-file bot.
// Modes: BOT_MODE=polling (default) or BOT_MODE=webhook.
//
// Required env:
//   TELEGRAM_BOT_TOKEN        - from @BotFather
//   NOAPAY_API_KEY            - 64 hex chars from NoaPay dashboard
//   NOAPAY_WEBHOOK_SECRET     - webhook secret from NoaPay dashboard (used for signing + webhook verify)
//
// Optional env:
//   BOT_MODE                  - "polling" (default) | "webhook"
//   WEBHOOK_PUBLIC_URL        - e.g. https://bot.example.com   (required in webhook mode)
//   WEBHOOK_LISTEN_ADDR       - default ":8080"
//   NOAPAY_BASE_URL           - default "https://noapay.org"
//   NOAPAY_CALLBACK_URL       - public https URL for NoaPay invoice callbacks (defaults to WEBHOOK_PUBLIC_URL + "/noapay/webhook")
//   DB_PATH                   - default "bot.db"
//   UNIT_PRICE_TOMAN          - default 1000 (bot key amounts must be multiples of the unit)
//   PRODUCT_NAME              - default "اشتراک"
//
// Build: go mod init noapaybot && go get github.com/mymmrac/telego modernc.org/sqlite && go build -o bot .

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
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
	"database/sql"
)

// ============================== CONFIG ==============================

var (
	telegramToken    = mustEnv("TELEGRAM_BOT_TOKEN")
	noaPayAPIKey     = mustEnv("NOAPAY_API_KEY")
	noaPaySecret     = mustEnv("NOAPAY_WEBHOOK_SECRET")
	botMode          = envOr("BOT_MODE", "polling")
	webhookPublicURL = os.Getenv("WEBHOOK_PUBLIC_URL")
	webhookAddr      = envOr("WEBHOOK_LISTEN_ADDR", ":8080")
	noaPayBase       = envOr("NOAPAY_BASE_URL", "https://noapay.org")
	noaPayCallback   = envOr("NOAPAY_CALLBACK_URL", strings.TrimRight(webhookPublicURL, "/")+"/noapay/webhook")
	dbPath           = envOr("DB_PATH", "bot.db")
	unitPrice        = envInt64("UNIT_PRICE_TOMAN", 1000)
	productName      = envOr("PRODUCT_NAME", "اشتراک")
)

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing required env: %s", k)
	}
	return v
}
func envInt64(k string, d int64) int64 {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return d
}

// ============================== STORAGE (SQLite) ==============================

type Store struct{ db *sql.DB }

func openStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	schema := `
CREATE TABLE IF NOT EXISTS orders (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_tg_id INTEGER NOT NULL,
  quantity INTEGER NOT NULL,
  amount_toman INTEGER NOT NULL,
  total_toman INTEGER NOT NULL,          -- buyer pays this (may include offset/fee)
  invoice_id TEXT UNIQUE,                -- NoaPay v2 invoice.id
  external_ref TEXT UNIQUE,              -- our order ref: "tg-<user>-<ts>"
  status TEXT NOT NULL DEFAULT 'created',
  -- created|awaiting_payment|under_review|paid|rejected|expired|cancelled|partial_payment
  reason TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_tg_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);

CREATE TABLE IF NOT EXISTS deliveries (
  delivery_id TEXT PRIMARY KEY,
  received_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS idem_keys (
  k TEXT PRIMARY KEY,
  body_hash TEXT NOT NULL,
  response TEXT NOT NULL,
  created_at INTEGER NOT NULL
);
`
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

type Order struct {
	ID         int64
	UserTG     int64
	Quantity   int64
	Amount     int64
	Total      int64
	InvoiceID  string
	ExternalRef string
	Status     string
	Reason     string
	CreatedAt  int64
	UpdatedAt  int64
}

func (s *Store) CreateOrder(ctx context.Context, o *Order) error {
	now := time.Now().Unix()
	o.CreatedAt, o.UpdatedAt = now, now
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO orders(user_tg_id,quantity,amount_toman,total_toman,invoice_id,external_ref,status,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?)`,
		o.UserTG, o.Quantity, o.Amount, o.Total, o.InvoiceID, o.ExternalRef, o.Status, o.CreatedAt, o.UpdatedAt)
	if err != nil {
		return err
	}
	o.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) UpdateInvoice(ctx context.Context, externalRef, invoiceID string, total int64) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE orders SET invoice_id=?, total_toman=?, status='awaiting_payment', updated_at=? WHERE external_ref=?`,
		invoiceID, total, time.Now().Unix(), externalRef)
	return err
}

func (s *Store) SetStatus(ctx context.Context, invoiceID, status, reason string) error {
	if status == "paid" {
		// never downgrade a paid order
		_, err := s.db.ExecContext(ctx,
			`UPDATE orders SET status='paid', reason=?, updated_at=? WHERE invoice_id=? AND status!='paid'`,
			reason, time.Now().Unix(), invoiceID)
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE orders SET status=?, reason=?, updated_at=? WHERE invoice_id=? AND status!='paid'`,
		status, reason, time.Now().Unix(), invoiceID)
	return err
}

func (s *Store) GetByExternalRef(ctx context.Context, ref string) (*Order, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id,user_tg_id,quantity,amount_toman,total_toman,invoice_id,external_ref,status,COALESCE(reason,''),created_at,updated_at
		 FROM orders WHERE external_ref=?`, ref)
	return scanOrder(row)
}
func (s *Store) GetByInvoiceID(ctx context.Context, id string) (*Order, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id,user_tg_id,quantity,amount_toman,total_toman,invoice_id,external_ref,status,COALESCE(reason,''),created_at,updated_at
		 FROM orders WHERE invoice_id=?`, id)
	return scanOrder(row)
}
func scanOrder(row *sql.Row) (*Order, error) {
	var o Order
	err := row.Scan(&o.ID, &o.UserTG, &o.Quantity, &o.Amount, &o.Total, &o.InvoiceID,
		&o.ExternalRef, &o.Status, &o.Reason, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &o, err
}

func (s *Store) MarkDelivery(ctx context.Context, id string) (bool, error) {
	if id == "" {
		return true, nil
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO deliveries(delivery_id,received_at) VALUES(?,?)`,
		id, time.Now().Unix())
	if err != nil {
		return false, err
	}
	var n int
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM deliveries WHERE delivery_id=?`, id).Scan(&n)
	return n == 1, nil
}

func (s *Store) PendingForReconcile(ctx context.Context, maxAgeSec int64) ([]*Order, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,user_tg_id,quantity,amount_toman,total_toman,invoice_id,external_ref,status,COALESCE(reason,''),created_at,updated_at
		 FROM orders WHERE status IN ('created','awaiting_payment','under_review') AND updated_at < ? LIMIT 50`,
		time.Now().Unix()-maxAgeSec)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserTG, &o.Quantity, &o.Amount, &o.Total, &o.InvoiceID,
			&o.ExternalRef, &o.Status, &o.Reason, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &o)
	}
	return out, rows.Err()
}

// ============================== NOAPAY v2 CLIENT ==============================

type NoaPay struct {
	base, apiKey, secret string
	http                 *http.Client
}

func NewNoaPay(base, key, secret string) *NoaPay {
	return &NoaPay{base: strings.TrimRight(base, "/"), apiKey: key, secret: secret,
		http: &http.Client{Timeout: 25 * time.Second}}
}

// signV2 builds the canonical request signature.
// canonical = ts + "\n" + nonce + "\n" + METHOD + "\n" + pathWithQuery + "\n" + sha256_hex(rawBody)
func (n *NoaPay) signV2(method, pathWithQuery string, rawBody []byte) (ts, nonce, sig string) {
	ts = strconv.FormatInt(time.Now().Unix(), 10)
	var nb [16]byte
	_, _ = rand.Read(nb[:])
	nonce = hex.EncodeToString(nb[:])
	sum := sha256.Sum256(rawBody)
	canonical := ts + "\n" + nonce + "\n" + strings.ToUpper(method) + "\n" + "/api/v2" + pathWithQuery + "\n" + hex.EncodeToString(sum[:])
	mac := hmac.New(sha256.New, []byte(n.secret))
	mac.Write([]byte(canonical))
	sig = "v1=" + hex.EncodeToString(mac.Sum(nil))
	return
}

type APIError struct {
	Status int
	Code   string
	Msg    string
	Data   json.RawMessage
}

func (e *APIError) Error() string { return fmt.Sprintf("noapay %d %s: %s", e.Status, e.Code, e.Msg) }

type envelope struct {
	Success   bool            `json:"success"`
	Data      json.RawMessage `json:"data"`
	Error     *string         `json:"error"`
	ErrorCode *string         `json:"error_code"`
	RequestID string          `json:"request_id"`
}

func (n *NoaPay) do(ctx context.Context, method, pathWithQuery string, body []byte, idemKey string) (*envelope, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, n.base+"/api/v2"+pathWithQuery, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", n.apiKey)
	// GET /api/v2 needs no signing; we sign everything else (always safe).
	if pathWithQuery != "" && !(method == http.MethodGet && pathWithQuery == "") {
		ts, nonce, sig := n.signV2(method, pathWithQuery, body)
		req.Header.Set("X-Starbot-Timestamp", ts)
		req.Header.Set("X-Starbot-Nonce", nonce)
		req.Header.Set("X-Starbot-Request-Signature", sig)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idemKey != "" {
		req.Header.Set("Idempotency-Key", idemKey)
	}
	resp, err := n.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	env := &envelope{}
	if err := json.Unmarshal(raw, env); err != nil {
		return nil, fmt.Errorf("noapay non-json %d: %s", resp.Status, string(raw[:min(len(raw), 200)]))
	}
	if !env.Success || resp.Status >= 400 {
		msg := ""
		if env.Error != nil {
			msg = *env.Error
		}
		code := ""
		if env.ErrorCode != nil {
			code = *env.ErrorCode
		}
		return env, &APIError{Status: resp.Status, Code: code, Msg: msg, Data: env.Data}
	}
	return env, nil
}

// retryWithBackoff retries on 429/5xx with exponential backoff.
func (n *NoaPay) call(ctx context.Context, method, path string, body []byte, idemKey string) (*envelope, error) {
	var lastErr error
	delay := 800 * time.Millisecond
	for attempt := 0; attempt < 4; attempt++ {
		env, err := n.do(ctx, method, path, body, idemKey)
		if err == nil {
			return env, nil
		}
		var ae *APIError
		if errors.As(err, &ae) && (ae.Status == 429 || ae.Status >= 500) {
			lastErr = err
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
				delay *= 2
				continue
			}
		}
		return env, err
	}
	return nil, lastErr
}

// ----- v2 payloads -----

type V2Invoice struct {
	ID         string `json:"id"`
	ExternalRef string `json:"external_ref"`
	Status     string `json:"status"`
	RawStatus  string `json:"raw_status"`
	Amount     struct {
		Currency          string  `json:"currency"`
		BaseToman         int64   `json:"base_toman"`
		UniqueOffsetToman int64   `json:"unique_offset_toman"`
		TotalToman        float64 `json:"total_toman"`
		TotalRial         int64   `json:"total_rial"`
		PaidToman         float64 `json:"paid_toman"`
		RemainingToman    *float64 `json:"remaining_toman"`
		RemainingRial     *float64 `json:"remaining_rial"`
		ExactAmountReq    bool    `json:"exact_amount_required"`
	} `json:"amount"`
	Card *struct {
		Source       string `json:"source"`
		Number       string `json:"number"`
		NumberMasked string `json:"number_masked"`
		Holder       string `json:"holder"`
		Bank         string `json:"bank"`
	} `json:"card"`
	Validity struct {
		ExpiresAt        time.Time `json:"expires_at"`
		ExpiresInSeconds int64     `json:"expires_in_seconds"`
	} `json:"validity"`
	CanChangeCard bool `json:"can_change_card"`
	Customer struct {
		TelegramID int64 `json:"telegram_id"`
	} `json:"customer"`
	Metadata  *string   `json:"metadata"`
	HostedURL string    `json:"hosted_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (n *NoaPay) CreateInvoice(ctx context.Context, userTG, qty int64, extRef, idemKey string) (*V2Invoice, error) {
	reqBody := map[string]any{
		"user_telegram_id": userTG,
		"quantity":         qty,
		"external_ref":     extRef,
		"on_open_invoice":  "return_existing",
		"callback_url":     noaPayCallback,
		"metadata":         extRef,
	}
	raw, _ := json.Marshal(reqBody)
	env, err := n.call(ctx, http.MethodPost, "/invoices", raw, idemKey)
	if err != nil {
		return nil, err
	}
	var out struct {
		Invoice V2Invoice `json:"invoice"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, err
	}
	return &out.Invoice, nil
}

func (n *NoaPay) GetInvoice(ctx context.Context, id string) (*V2Invoice, error) {
	env, err := n.call(ctx, http.MethodGet, "/invoices/"+id, nil, "")
	if err != nil {
		return nil, err
	}
	var out struct {
		Invoice V2Invoice `json:"invoice"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, err
	}
	return &out.Invoice, nil
}

func (n *NoaPay) UploadReceipt(ctx context.Context, id string, imageBytes []byte, mime string, idemKey string) (*V2Invoice, error) {
	b64 := base64.StdEncoding.EncodeToString(imageBytes)
	raw, _ := json.Marshal(map[string]string{"receipt_base64": b64})
	env, err := n.call(ctx, http.MethodPost, "/invoices/"+id+"/receipt", raw, idemKey)
	if err != nil {
		return nil, err
	}
	var out struct {
		Invoice V2Invoice `json:"invoice"`
		Receipt string    `json:"receipt"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, err
	}
	return &out.Invoice, nil
}

func (n *NoaPay) CancelInvoice(ctx context.Context, id string) error {
	_, err := n.call(ctx, http.MethodPost, "/invoices/"+id+"/cancel", []byte("{}"), "")
	return err
}

// ============================== NOAPAY WEBHOOK (verify) ==============================

var reV2 = regexp.MustCompile(`^t=(\d{10}),v1=([a-f0-9]{64})$`)

// VerifyNoaPayWebhook returns true only for an authentic, fresh webhook.
func VerifyNoaPayWebhook(rawBody []byte, sigHeader, secret string, nowSec int64) bool {
	if secret == "" {
		return false
	}
	m := reV2.FindStringSubmatch(sigHeader)
	if m == nil {
		return false
	}
	ts, _ := strconv.ParseInt(m[1], 10, 64)
	if diff := nowSec - ts; diff > 300 || diff < -300 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(m[1] + "."))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	given := m[2]
	return hmac.Equal([]byte(expected), []byte(given))
}

type NoaPayEvent struct {
	Event       string          `json:"event"`
	InvoiceID   string          `json:"invoice_token"` // v2 still uses "invoice_token" for id? see note below
	OrderCode   *string         `json:"order_code"`
	Status      string          `json:"status"`
	Quantity    int64           `json:"quantity"`
	TotalToman  string          `json:"total_toman"`
	Metadata    json.RawMessage `json:"metadata"`
	Timestamp   string          `json:"timestamp"`
	APIVersion  int             `json:"api_version"`
	ExternalRef string          `json:"external_ref"`
	Reason      *string         `json:"reason"`
	PaidToman   *float64        `json:"paid_toman"`
	Remaining   *float64        `json:"remaining_toman"`
}

// Note: per spec, webhook `invoice_token` field holds the invoice id (v2 invoice.id).
// We treat it as id and look up by invoice_id in DB.

func (n *NoaPayEvent) totalAsInt() (int64, bool) {
	if n.TotalToman == "" {
		return 0, false
	}
	// decimal string like "150000.00"
	f, err := strconv.ParseFloat(strings.TrimSpace(n.TotalToman), 64)
	if err != nil {
		return 0, false
	}
	return int64(round(f)), true
}
func round(f float64) float64 {
	if f < 0 {
		return float64(int64(f - 0.5))
	}
	return float64(int64(f + 0.5))
}

// ============================== BOT ==============================

type App struct {
	bot    *telego.Bot
	store  *Store
	noapay *NoaPay
	mu     sync.Mutex // serializes order creation per user
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	store, err := openStore(dbPath)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer store.db.Close()

	bot, err := telego.NewBot(telegramToken, telego.WithDefaultDebugLogger())
	if err != nil {
		log.Fatalf("telego: %v", err)
	}

	app := &App{bot: bot, store: store, noapay: NewNoaPay(noaPayBase, noaPayAPIKey, noaPaySecret)}

	// Reconcile cron: every 10 min.
	go app.reconcileLoop(context.Background())

	switch botMode {
	case "polling":
		if err := app.runPolling(); err != nil {
			log.Fatalf("polling: %v", err)
		}
	case "webhook":
		if webhookPublicURL == "" {
			log.Fatal("WEBHOOK_PUBLIC_URL is required in webhook mode")
		}
		if err := app.runWebhook(); err != nil {
			log.Fatalf("webhook: %v", err)
		}
	default:
		log.Fatalf("unknown BOT_MODE=%q (want polling|webhook)", botMode)
	}
}

// ============================== POLLING ==============================

func (a *App) runPolling() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	_ = a.bot.DeleteWebhook(ctx, &telego.DeleteWebhookParams{DropPendingUpdates: false})
	updates, err := a.bot.UpdatesViaLongPolling(ctx, &telego.GetUpdatesParams{Timeout: 30})
	if err != nil {
		return err
	}
	bh, err := th.NewBotHandler(a.bot, updates)
	if err != nil {
		return err
	}
	a.registerHandlers(bh)
	log.Println("polling started")
	return bh.StartWithContext(ctx)
}

// ============================== WEBHOOK ==============================

func (a *App) runWebhook() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	updates := make(chan telego.Update, 64)
	secretToken := randHex(24)

	mux := http.NewServeMux()

	// Telegram webhook
	mux.HandleFunc("/tg/webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Telegram-Bot-Api-Secret-Token") != secretToken {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		var upd telego.Update
		if err := json.Unmarshal(body, &upd); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		select {
		case updates <- upd:
		default:
			log.Printf("telegram update channel full, dropping update %d", upd.UpdateID)
		}
		w.WriteHeader(200)
	})

	// NoaPay webhook
	mux.HandleFunc("/noapay/webhook", a.handleNoaPayWebhook)

	// health
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	// Register Telegram webhook
	tgHookURL := strings.TrimRight(webhookPublicURL, "/") + "/tg/webhook"
	_ = a.bot.DeleteWebhook(ctx, &telego.DeleteWebhookParams{DropPendingUpdates: false})
	if err := a.bot.SetWebhook(ctx, &telego.SetWebhookParams{
		URL: tgHookURL, SecretToken: secretToken, MaxConnections: 40,
		AllowedUpdates: []string{"message", "callback_query"},
	}); err != nil {
		return fmt.Errorf("set telegram webhook: %w", err)
	}
	log.Printf("telegram webhook set to %s", tgHookURL)

	bh, err := th.NewBotHandler(a.bot, updates)
	if err != nil {
		return err
	}
	a.registerHandlers(bh)

	go func() {
		if err := bh.StartWithContext(ctx); err != nil {
			log.Printf("bot handler: %v", err)
		}
	}()

	srv := &http.Server{Addr: webhookAddr, Handler: mux}
	go func() {
		log.Printf("HTTP listening on %s", webhookAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http: %v", err)
		}
	}()

	<-ctx.Done()
	shutCtx, cancelShut := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShut()
	_ = srv.Shutdown(shutCtx)
	return nil
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ============================== NOAPAY WEBHOOK HANDLER ==============================

func (a *App) handleNoaPayWebhook(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "read", 400)
		return
	}
	sig := r.Header.Get("X-Starbot-Signature-V2")
	if !VerifyNoaPayWebhook(raw, sig, noaPaySecret, time.Now().Unix()) {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}
	delivery := r.Header.Get("X-Starbot-Delivery")
	// Deduplicate (spec: reply 200 and stop if already processed)
	fresh, err := a.store.MarkDelivery(r.Context(), delivery)
	if err != nil {
		log.Printf("dedupe err: %v", err)
	}
	if !fresh {
		w.WriteHeader(200)
		return
	}

	var evt NoaPayEvent
	if err := json.Unmarshal(raw, &evt); err != nil {
		log.Printf("bad webhook json: %v", err)
		w.WriteHeader(200) // ack to avoid retries of malformed payloads
		return
	}
	a.applyEvent(r.Context(), &evt)
	w.WriteHeader(200)
}

func (a *App) applyEvent(ctx context.Context, evt *NoaPayEvent) {
	if evt.Event == "ping" {
		return
	}
	// Find order by invoice_id (webhook field "invoice_token" == v2 invoice.id)
	order, _ := a.store.GetByInvoiceID(ctx, evt.InvoiceID)
	if order == nil && evt.ExternalRef != "" {
		order, _ = a.store.GetByExternalRef(ctx, evt.ExternalRef)
	}
	if order == nil {
		log.Printf("webhook for unknown invoice %q", evt.InvoiceID)
		return
	}
	// amount sanity (compare as ints; webhook is decimal string)
	if want, ok := evt.totalAsInt(); ok && order.Total > 0 && want != order.Total {
		log.Printf("webhook amount mismatch inv=%s got=%d want=%d", evt.InvoiceID, want, order.Total)
		// still continue: we trust the invoice; just log.
	}

	// Map webhook event -> our status
	var mapped string
	switch evt.Event {
	case "invoice.confirmed", "invoice.completed":
		mapped = "paid"
	case "invoice.rejected":
		mapped = "rejected"
	case "invoice.expired":
		mapped = "expired"
	case "invoice.cancelled":
		mapped = "cancelled"
	case "order.receipt_sent":
		mapped = "under_review"
	case "order.partial_payment":
		mapped = "partial_payment"
	default:
		log.Printf("ignored event %q", evt.Event)
		return
	}
	reason := ""
	if evt.Reason != nil {
		reason = *evt.Reason
	}
	if err := a.store.SetStatus(ctx, order.InvoiceID, mapped, reason); err != nil {
		log.Printf("status err: %v", err)
		return
	}
	// Notify user (best-effort, don't block webhook 200)
	go a.notifyUser(order, mapped, reason)
}

func (a *App) notifyUser(order *Order, status, reason string) {
	var msg string
	switch status {
	case "paid":
		msg = fmt.Sprintf("✅ پرداخت شما تأیید شد.\nسفارش: %s\nمبلغ: %d تومان\nممنون از خرید شما!", order.ExternalRef, order.Total)
	case "under_review":
		msg = fmt.Sprintf("📤 رسید شما دریافت شد و در حال بررسی است.\nسفارش: %s", order.ExternalRef)
	case "rejected":
		msg = fmt.Sprintf("❌ رسید شما رد شد.\nسفارش: %s\nدلیل: %s", order.ExternalRef, reasonOr(reason, "نامشخص"))
	case "expired":
		msg = fmt.Sprintf("⏰ فاکتور منقضی شد.\nسفارش: %s", order.ExternalRef)
	case "cancelled":
		msg = fmt.Sprintf("🚫 فاکتور لغو شد.\nسفارش: %s", order.ExternalRef)
	case "partial_payment":
		msg = fmt.Sprintf("💸 پرداخت ناقص ثبت شد. لطفاً مابقی را واریز کنید.\nسفارش: %s", order.ExternalRef)
	default:
		return
	}
	_, _ = a.bot.SendMessage(context.Background(), tu.Message(tu.ID(order.UserTG), msg))
}
func reasonOr(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// ============================== TELEGO HANDLERS ==============================

func (a *App) registerHandlers(bh *th.BotHandler) {
	bh.Handle(func(ctx *th.Context, u telego.Update) error {
		if u.Message == nil {
			return nil
		}
		return a.handleMessage(ctx, u.Message)
	}, th.AnyMessage())

	bh.Handle(func(ctx *th.Context, u telego.Update) error {
		if u.CallbackQuery == nil {
			return nil
		}
		return a.handleCallback(ctx, u.CallbackQuery)
	}, th.AnyCallbackQuery())
}

func (a *App) handleMessage(ctx *th.Context, msg *telego.Message) error {
	chatID := msg.Chat.ID
	user := msg.From
	if user == nil {
		return nil
	}

	switch {
	case msg.Text == "/start" || msg.Text == "/help":
		return a.sendWelcome(chatID, user)
	case msg.Text == "/order" || msg.Text == "🛒 خرید":
		return a.askQuantity(chatID)
	case strings.HasPrefix(msg.Text, "/status"):
		return a.sendStatus(chatID, user.ID)
	case msg.Photo != nil:
		return a.handleReceiptPhoto(ctx, chatID, user.ID, msg.Photo)
	case msg.Document != nil && strings.HasPrefix(msg.Document.MimeType, "image/"):
		return a.handleReceiptDocument(ctx, chatID, user.ID, msg.Document)
	}
	return nil
}

func (a *App) sendWelcome(chatID int64, user *telego.User) error {
	text := fmt.Sprintf(
		"سلام %s 👋\n\nبه ربات %s خوش آمدید.\n\n"+
			"دستورات:\n"+
			"🛒 خرید: /order یا دکمهٔ خرید\n"+
			"📊 وضعیت سفارش‌ها: /status\n\n"+
			"قیمت هر واحد: %d تومان",
		user.FirstName, productName, unitPrice)
	kb := tu.InlineKeyboard(
		tu.InlineKeyboardRow(tu.InlineKeyboardButton("🛒 خرید").WithCallbackData("buy")),
	)
	_, err := a.bot.SendMessage(context.Background(),
		tu.Message(tu.ID(chatID), text).WithReplyMarkup(kb))
	return err
}

func (a *App) askQuantity(chatID int64) error {
	// Show quick options
	opts := []int64{1, 2, 3, 5, 10}
	rows := make([][]telego.InlineKeyboardButton, 0, 3)
	var row []telego.InlineKeyboardButton
	for i, q := range opts {
		btn := tu.InlineKeyboardButton(fmt.Sprintf("%d عدد — %d تومان", q, q*unitPrice)).
			WithCallbackData(fmt.Sprintf("qty:%d", q))
		row = append(row, btn)
		if (i+1)%2 == 0 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	_, err := a.bot.SendMessage(context.Background(),
		tu.Message(tu.ID(chatID), fmt.Sprintf("تعداد %s را انتخاب کنید (قیمت هر واحد %d تومان):", productName, unitPrice)).
			WithReplyMarkup(&telego.InlineKeyboardMarkup{InlineKeyboard: rows}))
	return err
}

func (a *App) handleCallback(ctx *th.Context, cb *telego.CallbackQuery) error {
	_, _ = a.bot.AnswerCallbackQuery(context.Background(),
		&telego.AnswerCallbackQueryParams{CallbackQueryID: cb.ID})

	data := cb.Data
	switch {
	case data == "buy":
		return a.askQuantity(cb.Message.GetChat().ID)
	case strings.HasPrefix(data, "qty:"):
		qty, _ := strconv.ParseInt(strings.TrimPrefix(data, "qty:"), 10, 64)
		if qty <= 0 {
			qty = 1
		}
		return a.startOrder(ctx.Context(), cb.Message.GetChat().ID, cb.From.ID, qty)
	case data == "retry":
		return a.askQuantity(cb.Message.GetChat().ID)
	case strings.HasPrefix(data, "pay:"):
		ref := strings.TrimPrefix(data, "pay:")
		return a.reissuePayment(cb.Message.GetChat().ID, ref)
	}
	return nil
}

func (a *App) startOrder(ctx context.Context, chatID, userID, qty int64) error {
	amount := qty * unitPrice
	extRef := fmt.Sprintf("tg-%d-%d", userID, time.Now().UnixNano())

	// persist order before calling API
	order := &Order{
		UserTG: userID, Quantity: qty, Amount: amount, Total: amount,
		ExternalRef: extRef, Status: "created",
	}
	if err := a.store.CreateOrder(ctx, order); err != nil {
		return a.replyErr(chatID, "خطای ذخیره‌سازی سفارش")
	}

	inv, err := a.noapay.CreateInvoice(ctx, userID, qty, extRef, extRef)
	if err != nil {
		return a.replyErr(chatID, explainNoaPay(err))
	}
	totalInt := int64(round(inv.Amount.TotalToman))
	if err := a.store.UpdateInvoice(ctx, extRef, inv.ID, totalInt); err != nil {
		log.Printf("update invoice: %v", err)
	}

	// Build message
	cardLine := ""
	if inv.Card != nil {
		cardLine = fmt.Sprintf("کارت: <code>%s</code>\nبانک: %s\nبه نام: %s\n",
			inv.Card.Number, inv.Card.Bank, inv.Card.Holder)
	}
	text := fmt.Sprintf(
		"🧾 <b>فاکتور جدید</b>\n"+
			"شناسه: <code>%s</code>\n"+
			"تعداد: %d × %d تومان\n"+
			"<b>مبلغ دقیق واریز: %d تومان</b> (دقیقاً همین مبلغ)\n\n"+
			"%s\n"+
			"⏰ اعتبار تا %s\n\n"+
			"پس از واریز، <b>عکس رسید</b> را همین‌جا ارسال کنید. پرداخت پس از تأیید انجام می‌شود.",
		extRef, qty, unitPrice, totalInt, cardLine,
		inv.Validity.ExpiresAt.UTC().Format("2006-01-02 15:04:05 UTC"))

	// hosted_url + retry button
	kb := tu.InlineKeyboard(
		tu.InlineKeyboardRow(tu.InlineKeyboardButton("🌐 صفحهٔ پرداخت").WithURL(inv.HostedURL)),
		tu.InlineKeyboardRow(tu.InlineKeyboardButton("♻️ ارسال مجدد فاکتور").WithCallbackData("pay:"+extRef)),
	)
	_, err = a.bot.SendMessage(context.Background(),
		tu.Message(tu.ID(chatID), text).
			WithParseMode(telego.ModeHTML).
			WithReplyMarkup(kb))
	return err
}

func (a *App) reissuePayment(chatID int64, extRef string) error {
	// Re-fetch from API to surface the existing open invoice
	order, err := a.store.GetByExternalRef(context.Background(), extRef)
	if err != nil || order == nil || order.InvoiceID == "" {
		return a.replyErr(chatID, "سفارش یافت نشد.")
	}
	inv, err := a.noapay.GetInvoice(context.Background(), order.InvoiceID)
	if err != nil {
		return a.replyErr(chatID, explainNoaPay(err))
	}
	if inv.Status == "awaiting_payment" && inv.Card != nil {
		text := fmt.Sprintf(
			"🧾 <b>فاکتور فعال</b>\nشناسه: <code>%s</code>\n<b>مبلغ: %d تومان</b>\nکارت: <code>%s</code>\nبانک: %s\nبه نام: %s\n\n"+
				"⏰ اعتبار تا %s",
			extRef, int64(round(inv.Amount.TotalToman)),
			inv.Card.Number, inv.Card.Bank, inv.Card.Holder,
			inv.Validity.ExpiresAt.UTC().Format("2006-01-02 15:04:05 UTC"))
		kb := tu.InlineKeyboard(tu.InlineKeyboardRow(tu.InlineKeyboardButton("🌐 صفحهٔ پرداخت").WithURL(inv.HostedURL)))
		_, err := a.bot.SendMessage(context.Background(),
			tu.Message(tu.ID(chatID), text).WithParseMode(telego.ModeHTML).WithReplyMarkup(kb))
		return err
	}
	// Not open anymore; show current status
	return a.sendOneStatus(chatID, order)
}

func (a *App) sendStatus(chatID int64, userID int64) error {
	orders, err := a.listOrdersByUser(context.Background(), userID, 10)
	if err != nil {
		return a.replyErr(chatID, "خطا در واکشی سفارش‌ها")
	}
	if len(orders) == 0 {
		_, err := a.bot.SendMessage(context.Background(), tu.Message(tu.ID(chatID), "هنوز سفارشی ندارید."))
		return err
	}
	var b strings.Builder
	b.WriteString("📋 <b>سفارش‌های شما</b>\n\n")
	for _, o := range orders {
		b.WriteString(fmt.Sprintf("• <code>%s</code> — %d تومان — <b>%s</b>\n",
			o.ExternalRef, o.Total, statusFa(o.Status)))
		if o.Reason != "" {
			b.WriteString(fmt.Sprintf("  دلیل: %s\n", o.Reason))
		}
	}
	_, err = a.bot.SendMessage(context.Background(),
		tu.Message(tu.ID(chatID), b.String()).WithParseMode(telego.ModeHTML))
	return err
}

func (a *App) sendOneStatus(chatID int64, o *Order) error {
	_, err := a.bot.SendMessage(context.Background(),
		tu.Message(tu.ID(chatID), fmt.Sprintf("سفارش <code>%s</code>\nمبلغ: %d تومان\nوضعیت: <b>%s</b>",
			o.ExternalRef, o.Total, statusFa(o.Status))).WithParseMode(telego.ModeHTML))
	return err
}

func (a *App) listOrdersByUser(ctx context.Context, userID int64, limit int) ([]*Order, error) {
	rows, err := a.store.db.QueryContext(ctx,
		`SELECT id,user_tg_id,quantity,amount_toman,total_toman,invoice_id,external_ref,status,COALESCE(reason,''),created_at,updated_at
		 FROM orders WHERE user_tg_id=? ORDER BY id DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserTG, &o.Quantity, &o.Amount, &o.Total, &o.InvoiceID,
			&o.ExternalRef, &o.Status, &o.Reason, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &o)
	}
	return out, nil
}

// ============================== RECEIPT UPLOAD ==============================

func (a *App) handleReceiptPhoto(ctx *th.Context, chatID, userID int64, photo []telego.PhotoSize) error {
	// pick largest
	largest := photo[0]
	for _, p := range photo {
		if p.FileSize > largest.FileSize {
			largest = p
		}
	}
	return a.uploadReceipt(chatID, userID, largest.FileID)
}

func (a *App) handleReceiptDocument(ctx *th.Context, chatID, userID int64, doc *telego.Document) error {
	return a.uploadReceipt(chatID, userID, doc.FileID)
}

func (a *App) uploadReceipt(chatID, userID int64, fileID string) error {
	// find latest non-final order for user
	order, err := a.latestOpenOrderForUser(context.Background(), userID)
	if err != nil || order == nil || order.InvoiceID == "" {
		_, _ = a.bot.SendMessage(context.Background(),
			tu.Message(tu.ID(chatID), "سفارش بازی برای ارسال رسید پیدا نشد. ابتدا /order را بزنید."))
		return nil
	}

	// download the file
	file, err := a.bot.GetFile(context.Background(), &telego.GetFileParams{FileID: fileID})
	if err != nil {
		log.Printf("getFile: %v", err)
		return a.replyErr(chatID, "خطا در دریافت فایل از تلگرام")
	}
	rc, err := a.bot.DownloadFileWithContext(context.Background(), file)
	if err != nil {
		log.Printf("download: %v", err)
		return a.replyErr(chatID, "خطا در دانلود فایل")
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, 10<<20))
	if err != nil {
		return a.replyErr(chatID, "خطا در خواندن فایل")
	}

	// upload to NoaPay (base64 JSON path)
	mime := "image/jpeg"
	if strings.HasSuffix(strings.ToLower(file.FilePath), ".png") {
		mime = "image/png"
	} else if strings.HasSuffix(strings.ToLower(file.FilePath), ".webp") {
		mime = "image/webp"
	}
	if _, err := a.noapay.UploadReceipt(context.Background(), order.InvoiceID, data, mime, "receipt:"+order.ExternalRef); err != nil {
		log.Printf("upload receipt: %v", err)
		return a.replyErr(chatID, explainNoaPay(err))
	}
	_ = a.store.SetStatus(context.Background(), order.InvoiceID, "under_review", "")
	_, err = a.bot.SendMessage(context.Background(),
		tu.Message(tu.ID(chatID), "✅ رسید شما دریافت شد و در حال بررسی است. نتیجه پس از تأیید اعلام می‌شود."))
	return err
}

func (a *App) latestOpenOrderForUser(ctx context.Context, userID int64) (*Order, error) {
	row := a.store.db.QueryRowContext(ctx,
		`SELECT id,user_tg_id,quantity,amount_toman,total_toman,invoice_id,external_ref,status,COALESCE(reason,''),created_at,updated_at
		 FROM orders WHERE user_tg_id=? AND status IN ('awaiting_payment','partial_payment') AND invoice_id!=''
		 ORDER BY id DESC LIMIT 1`, userID)
	return scanOrder(row)
}

// ============================== RECONCILE ==============================

func (a *App) reconcileLoop(ctx context.Context) {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.reconcileOnce(ctx)
		}
	}
}

func (a *App) reconcileOnce(ctx context.Context) {
	orders, err := a.store.PendingForReconcile(ctx, 120) // older than 2 min
	if err != nil {
		log.Printf("reconcile query: %v", err)
		return
	}
	for _, o := range orders {
		if o.InvoiceID == "" {
			continue
		}
		inv, err := a.noapay.GetInvoice(ctx, o.InvoiceID)
		if err != nil {
			log.Printf("reconcile get %s: %v", o.InvoiceID, err)
			continue
		}
		var mapped string
		switch inv.Status {
		case "paid":
			mapped = "paid"
		case "rejected":
			mapped = "rejected"
		case "expired":
			mapped = "expired"
		case "cancelled":
			mapped = "cancelled"
		case "under_review":
			mapped = "under_review"
		case "partial_payment":
			mapped = "partial_payment"
		default:
			continue
		}
		if mapped == o.Status {
			continue
		}
		_ = a.store.SetStatus(ctx, o.InvoiceID, mapped, "")
		go a.notifyUser(o, mapped, "")
	}
}

// ============================== HELPERS ==============================

func (a *App) replyErr(chatID int64, msg string) error {
	_, err := a.bot.SendMessage(context.Background(), tu.Message(tu.ID(chatID), "⚠️ "+msg))
	return err
}

func explainNoaPay(err error) string {
	var ae *APIError
	if errors.As(err, &ae) {
		switch ae.Code {
		case "INVALID_API_KEY", "API_KEY_DISABLED":
			return "کلید API نامعتبر یا غیرفعال است."
		case "API_KEY_PENDING_APPROVAL", "API_KEY_REJECTED", "API_BLOCKED":
			return "کلید API در انتظار تأیید یا مسدود است."
		case "CUSTOM_GATEWAY_DISABLED":
			return "درگاه سفارشی برای این کلید فعال نیست. با پشتیبانی تماس بگیرید."
		case "PLATFORM_CARD_NOT_ALLOWED":
			return "این کلید اجازهٔ کارت پلتفرم را ندارد."
		case "OPEN_INVOICE_EXISTS":
			return "یک فاکتور باز دارید. ابتدا آن را پرداخت یا لغو کنید."
		case "RATE_LIMIT_EXCEEDED":
			return "محدودیت نرخ درخواست. لطفاً چند لحظه بعد تلاش کنید."
		case "NO_CARDS_AVAILABLE", "NO_OWNER_CARDS", "OWNER_CARDS_PENDING":
			return "کارت دریافت‌کننده در دسترس نیست. با پشتیبانی تماس بگیرید."
		case "INVALID_AMOUNT", "INVALID_QUANTITY":
			return fmt.Sprintf("مبلغ/تعداد نامعتبر است. مبلغ باید مضربی از %d تومان باشد.", unitPrice)
		case "BOT_OFFLINE":
			return "ربات خارج از ساعات کاری است."
		case "SIGNING_SECRET_MISSING", "SIGNATURE_REQUIRED", "INVALID_SIGNATURE":
			return "خطای امضای درخواست. با مدیر تماس بگیرید."
		case "INVOICE_EXPIRED":
			return "فاکتور منقضی شده است."
		case "INVOICE_ALREADY_PROCESSED":
			return "این فاکتور قبلاً پردازش شده است."
		case "FILE_TOO_LARGE", "INVALID_FILE", "NO_FILE":
			return "فایل رسید نامعتبر یا بزرگ‌تر از ۱۰ مگابایت است."
		case "IDEMPOTENCY_CONFLICT":
			return "تعارض تکرار درخواست. دوباره تلاش کنید."
		}
		return fmt.Sprintf("خطای درگاه (%s): %s", ae.Code, ae.Msg)
	}
	return "ارتباط با درگاه پرداخت برقرار نشد. دوباره تلاش کنید."
}

func statusFa(s string) string {
	switch s {
	case "created":
		return "ایجاد شده"
	case "awaiting_payment":
		return "در انتظار پرداخت"
	case "under_review":
		return "در حال بررسی"
	case "paid":
		return "پرداخت شده"
	case "rejected":
		return "رد شده"
	case "expired":
		return "منقضی شده"
	case "cancelled":
		return "لغو شده"
	case "partial_payment":
		return "پرداخت ناقص"
	}
	return s
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
