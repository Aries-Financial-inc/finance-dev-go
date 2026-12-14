// Hand-maintained WebSocket wiring. It lives outside the generated files so
// that generation, and the test compile step, never depend on persistent
// edits to generated code.

package financedev

import (
	"runtime"
	"sync"
	"weak"

	"github.com/Aries-financial-inc/finance-dev-go/websocket"
)

// WebSocket is the WebSocket namespace returned by FinanceDev.WebSocket. It
// opens authenticated market, chart and account streams. See the websocket
// package.
type WebSocket = websocket.SDK

// webSockets caches each client's WebSocket namespace, so that repeated calls
// share one namespace and its client-credentials token cache. Keys are weak:
// an entry is removed once its client is garbage collected.
var webSockets sync.Map // weak.Pointer[FinanceDev] -> *WebSocket

// WebSocket returns the client's WebSocket namespace, created on first use
// and reused afterwards. Streams opened without an access token or token
// provider obtain client-credentials tokens from the SDK security, using the
// SDK's HTTP client.
func (s *FinanceDev) WebSocket() *WebSocket {
	key := weak.Make(s)
	if ws, ok := webSockets.Load(key); ok {
		return ws.(*WebSocket)
	}
	ws, loaded := webSockets.LoadOrStore(key, newWebSocket(s))
	if !loaded {
		runtime.AddCleanup(s, func(k weak.Pointer[FinanceDev]) { webSockets.Delete(k) }, key)
	}
	return ws.(*WebSocket)
}

// newWebSocket creates the WebSocket namespace for sdk. It must not retain
// sdk itself, or the weak cache entry would keep the client alive.
func newWebSocket(sdk *FinanceDev) *WebSocket {
	cfg := sdk.sdkConfiguration
	opts := []websocket.SDKOption{websocket.WithUserAgent(cfg.UserAgent)}
	if cfg.Security != nil {
		opts = append(opts, websocket.WithSecuritySource(cfg.Security))
	}
	if cfg.Client != nil {
		opts = append(opts, websocket.WithTokenHTTPClient(cfg.Client))
	}
	return websocket.New(opts...)
}
