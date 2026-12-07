package lucky

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchAllParsesLuckyProxiesAndStunWithForceDisabled(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("openToken") != "demo-open-tok" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/lucky/api/webservice/rules":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 0,
				"list": []map[string]any{
					{
						"RuleName": "Main-TLS",
						"Enable":   true,
						"ProxyList": []map[string]any{
							{
								"Remark":    "Emby",
								"Enable":    true,
								"Domains":   []string{"emby.example.com"},
								"Locations": []string{"http://192.168.1.10:8096"},
							},
							{
								"Remark":    "PVE",
								"Enable":    false,
								"Domains":   []string{"pve.example.com"},
								"Locations": []string{"https://192.168.1.20:8006"},
							},
						},
					},
				},
			})
		case "/lucky/api/stunrulelist":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 0,
				"list": []map[string]any{
					{
						"Name":       "WG-Home",
						"Enable":     true,
						"Type":       "udp",
						"ListenPort": 25000,
						"TargetAddr": "192.168.1.1",
						"TargetPort": 50000,
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	res, err := FetchAll(context.Background(), ts.URL+"/lucky", "demo-open-tok", true)
	if err != nil {
		t.Fatalf("FetchAll failed: %v", err)
	}
	if len(res.Proxies) != 2 || len(res.Tunnels) != 1 {
		t.Fatalf("unexpected counts: proxies=%d tunnels=%d", len(res.Proxies), len(res.Tunnels))
	}
	if res.Proxies[0].WillEnable || !res.Proxies[0].Websocket {
		t.Fatalf("expected Emby disabled & websocket=true, got %+v", res.Proxies[0])
	}
	if res.Proxies[1].Mode != "admin" || !res.Proxies[1].TLSInsecureSkipVerify {
		t.Fatalf("expected PVE admin & tlsInsecure=true, got %+v", res.Proxies[1])
	}
	if res.Tunnels[0].Protocol != "UDP" || res.Tunnels[0].ForwardTarget != "192.168.1.1:50000" || res.Tunnels[0].WillEnable {
		t.Fatalf("unexpected tunnel parsed: %+v", res.Tunnels[0])
	}
}
