package binance

import "testing"

func TestBinanceSymbol(t *testing.T) {
	if got := binanceSymbol("BTC_USDT"); got != "BTCUSDT" {
		t.Fatalf("symbol=%s", got)
	}
}

func TestSign(t *testing.T) {
	got := sign("a=1&b=2", "secret")
	want := "604fe97c66c6393ff22e3cae366eee1131e351ebc736bf12f5d62e1755b7a233"
	if got != want {
		t.Fatalf("signature=%s want %s", got, want)
	}
}
