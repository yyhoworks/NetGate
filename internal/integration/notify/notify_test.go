package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebhookAndTelegramDelivery(t *testing.T) {
	var gotWebhook WebhookEvent
	var gotTgText string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/hook":
			_ = json.NewDecoder(r.Body).Decode(&gotWebhook)
		case "/botdemo-token/sendMessage":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotTgText = body["text"]
		default:
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	err := SendWebhook(context.Background(), ts.URL+"/hook", WebhookEvent{
		TunnelID: "web", Protocol: "TCP", PublicIP: "198.51.100.42", PublicPort: 39123, Timestamp: "2026-12-07T14:00:00Z",
	})
	if err != nil || gotWebhook.PublicPort != 39123 {
		t.Fatalf("webhook failed: err=%v got=%+v", err, gotWebhook)
	}

	err = SendTelegram(context.Background(), TelegramConfig{
		BotToken: "demo-token", ChatID: "12345", BaseURL: ts.URL,
	}, "NetGate test port updated")
	if err != nil || gotTgText != "NetGate test port updated" {
		t.Fatalf("telegram failed: err=%v text=%q", err, gotTgText)
	}
}
