package binance

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/BitBanknz/bitbank-binance-bot/internal/config"
	"github.com/BitBanknz/bitbank-binance-bot/internal/exchange"
)

type Client struct {
	cfg  config.Config
	http *http.Client
}

func NewClient(cfg config.Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}
}

func (c *Client) PlaceMarketOrder(ctx context.Context, order exchange.OrderIntent) (exchange.OrderResult, error) {
	if !c.cfg.LiveEnabled() {
		raw, _ := json.Marshal(order)
		return exchange.OrderResult{ClientOrderID: order.ClientOrderID, Raw: string(raw), DryRun: true}, nil
	}
	if c.cfg.ExchangeAPIKey == "" || c.cfg.ExchangeAPISecret == "" {
		return exchange.OrderResult{}, fmt.Errorf("missing Binance credentials")
	}
	params := url.Values{}
	params.Set("symbol", binanceSymbol(order.Pair))
	params.Set("side", strings.ToUpper(order.Side))
	params.Set("type", "MARKET")
	params.Set("newClientOrderId", safeClientOrderID(order.ClientOrderID, 36))
	params.Set("recvWindow", "5000")
	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))
	if strings.EqualFold(order.Side, "BUY") {
		params.Set("quoteOrderQty", formatAmount(order.QuoteAmount))
	} else {
		params.Set("quantity", formatAmount(order.BaseAmount))
	}
	payload := params.Encode()
	params.Set("signature", sign(payload, c.cfg.ExchangeAPISecret))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.ExchangeBaseURL+"/api/v3/order?"+params.Encode(), bytes.NewReader(nil))
	if err != nil {
		return exchange.OrderResult{}, err
	}
	req.Header.Set("X-MBX-APIKEY", c.cfg.ExchangeAPIKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return exchange.OrderResult{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return exchange.OrderResult{}, fmt.Errorf("binance status=%d body=%s", resp.StatusCode, string(body))
	}
	var parsed struct {
		OrderID       int64  `json:"orderId"`
		ClientOrderID string `json:"clientOrderId"`
	}
	_ = json.Unmarshal(body, &parsed)
	return exchange.OrderResult{
		ID:            strconv.FormatInt(parsed.OrderID, 10),
		ClientOrderID: firstNonEmpty(parsed.ClientOrderID, order.ClientOrderID),
		Raw:           string(body),
	}, nil
}

func binanceSymbol(pair string) string {
	return strings.NewReplacer("_", "", "/", "", "-", "").Replace(strings.ToUpper(pair))
}

func sign(payload, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func formatAmount(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func safeClientOrderID(raw string, max int) string {
	clean := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			return r
		}
		return -1
	}, raw)
	if len(clean) > max {
		return clean[:max]
	}
	return clean
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
