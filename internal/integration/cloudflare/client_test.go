package cloudflare

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpsertRecordIdempotentAndUpdate(t *testing.T) {
	currentContent := "198.51.100.42:38000"
	putCount := 0

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-tok" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/zones":
			_ = json.NewEncoder(w).Encode(map[string]any{"result": []map[string]string{{"id": "z1"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/zones/z1/dns_records":
			_ = json.NewEncoder(w).Encode(map[string]any{"result": []Record{{ID: "r1", Type: "TXT", Name: "wg.example.com", Content: currentContent}}})
		case r.Method == http.MethodPut && r.URL.Path == "/zones/z1/dns_records/r1":
			var rec Record
			_ = json.NewDecoder(r.Body).Decode(&rec)
			currentContent = rec.Content
			putCount++
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	cli := NewClient("test-tok").WithBaseURL(ts.URL)

	// Same content -> no PUT
	changed, err := cli.UpsertRecord(context.Background(), "example.com", Record{Type: "TXT", Name: "wg.example.com", Content: "198.51.100.42:38000"})
	if err != nil || changed || putCount != 0 {
		t.Fatalf("expected no-op upsert, changed=%v putCount=%d err=%v", changed, putCount, err)
	}

	// New content -> PUT once
	changed, err = cli.UpsertRecord(context.Background(), "example.com", Record{Type: "TXT", Name: "wg.example.com", Content: "198.51.100.42:39001"})
	if err != nil || !changed || putCount != 1 {
		t.Fatalf("expected updated upsert, changed=%v putCount=%d err=%v", changed, putCount, err)
	}
}
