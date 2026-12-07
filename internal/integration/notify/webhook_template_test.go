package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendWebhookTemplateGET(t *testing.T) {
	var gotMethod, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	tpl := srv.URL + "/sync?ip=#{ip}&port=#{port}&addr=#{ipAddr}"
	err := SendWebhook(context.Background(), tpl, WebhookEvent{
		TunnelID:   "web",
		Protocol:   "TCP",
		PublicIP:   "198.51.100.42",
		PublicPort: 38264,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Fatalf("expected GET for template webhook, got %s", gotMethod)
	}
	wantQuery := "ip=198.51.100.42&port=38264&addr=198.51.100.42%3A38264"
	if gotQuery != wantQuery {
		t.Fatalf("expected query %q, got %q", wantQuery, gotQuery)
	}
}
