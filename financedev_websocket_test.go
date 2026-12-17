// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package financedev_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	financedev "github.com/Aries-Financial-inc/finance-dev-go"
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
	"github.com/Aries-Financial-inc/finance-dev-go/websocket"
	ws "github.com/coder/websocket"
)

func TestWebSocketNamespaceIsWiredIntoTheSDK(t *testing.T) {
	sdk := financedev.New()
	if sdk.WebSocket() == nil {
		t.Fatal("FinanceDev.WebSocket() is nil")
	}
	first, second := sdk.WebSocket(), sdk.WebSocket()
	if first != second {
		t.Fatal("FinanceDev.WebSocket() returned a new namespace on a second call")
	}
	if financedev.New().WebSocket() == sdk.WebSocket() {
		t.Fatal("two clients share one WebSocket namespace")
	}
	if sdk.WebSocket().Market.Endpoint() != websocket.MarketURL ||
		sdk.WebSocket().Chart.Endpoint() != websocket.ChartURL ||
		sdk.WebSocket().Account.Endpoint() != websocket.AccountURL {
		t.Fatal("unexpected endpoints")
	}
}

// TestWebSocketUsesSDKClientCredentials connects through FinanceDev with only
// client credentials configured: the stream must fetch a token from the SDK's
// token URL and authenticate the socket with it.
func TestWebSocketUsesSDKClientCredentials(t *testing.T) {
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.PostForm.Get("client_id") != "client" || r.PostForm.Get("client_secret") != "secret" {
			http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"access_token":"issued-token","expires_in":3600}`))
	}))
	defer tokens.Close()

	var mu sync.Mutex
	var authTokens []string
	var userAgent string
	sockets := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		userAgent = r.Header.Get("User-Agent")
		mu.Unlock()
		conn, err := ws.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		for {
			_, frame, err := conn.Read(r.Context())
			if err != nil {
				return
			}
			var msg struct {
				ID      string `json:"id"`
				Payload struct {
					Body struct {
						Token string `json:"token"`
					} `json:"body"`
				} `json:"payload"`
			}
			_ = json.Unmarshal(frame, &msg)
			mu.Lock()
			authTokens = append(authTokens, msg.Payload.Body.Token)
			mu.Unlock()
			reply, _ := json.Marshal(map[string]any{"type": "event", "payload": map[string]any{"action": "authSuccess", "id": msg.ID}})
			_ = conn.Write(r.Context(), ws.MessageText, reply)
		}
	}))
	defer sockets.Close()

	sdk := financedev.New(financedev.WithSecurity(components.Security{
		ClientID:     financedev.String("client"),
		ClientSecret: financedev.String("secret"),
		TokenURL:     financedev.String(tokens.URL),
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cfg := websocket.DefaultConfig()
	cfg.PingInterval = time.Minute
	stream, err := sdk.WebSocket().Market.Connect(ctx,
		websocket.WithURL("ws"+strings.TrimPrefix(sockets.URL, "http")),
		websocket.WithConfig(cfg))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	mu.Lock()
	defer mu.Unlock()
	if stream.State() != websocket.StateReady || len(authTokens) != 1 || authTokens[0] != "issued-token" {
		t.Fatalf("state = %s, auth tokens = %v", stream.State(), authTokens)
	}
	if !strings.HasPrefix(userAgent, "speakeasy-sdk/go") {
		t.Fatalf("handshake User-Agent = %q", userAgent)
	}
}
