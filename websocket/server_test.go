// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	ws "github.com/coder/websocket"
)

// received is one message the fake server read, tagged with the number of
// the connection (from 1) that carried it.
type received struct {
	conn int
	msg  map[string]any
}

// serverConn is the server side of one client connection.
type serverConn struct {
	n      int
	socket *ws.Conn
	ctx    context.Context
}

// send writes values as one newline-delimited JSON frame.
func (c *serverConn) send(values ...any) {
	lines := make([]string, len(values))
	for i, value := range values {
		encoded, _ := json.Marshal(value)
		lines[i] = string(encoded)
	}
	_ = c.socket.Write(c.ctx, ws.MessageText, []byte(strings.Join(lines, "\n")))
}

func (c *serverConn) sendRaw(frame string) {
	_ = c.socket.Write(c.ctx, ws.MessageText, []byte(frame))
}

func (c *serverConn) close() {
	_ = c.socket.Close(ws.StatusNormalClosure, "")
}

// handlerFunc answers one message. Return false to stop serving the
// connection.
type handlerFunc func(c *serverConn, msg map[string]any) bool

// fakeServer is a local protocol server for tests.
type fakeServer struct {
	t        *testing.T
	srv      *httptest.Server
	handle   handlerFunc
	mu       sync.Mutex
	messages []received
	conns    int
	// reject makes the handshake of connection n fail when it returns true.
	reject func(n int) bool
}

func newFakeServer(t *testing.T, handle handlerFunc) *fakeServer {
	t.Helper()
	s := &fakeServer{t: t, handle: handle}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

func (s *fakeServer) url() string {
	return "ws" + strings.TrimPrefix(s.srv.URL, "http")
}

func (s *fakeServer) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.conns++
	n := s.conns
	reject := s.reject
	s.mu.Unlock()
	if reject != nil && reject(n) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	socket, err := ws.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer socket.CloseNow()
	conn := &serverConn{n: n, socket: socket, ctx: r.Context()}
	for {
		_, frame, err := socket.Read(r.Context())
		if err != nil {
			return
		}
		for _, line := range strings.Split(string(frame), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var msg map[string]any
			if err := json.Unmarshal([]byte(line), &msg); err != nil {
				s.t.Errorf("server received invalid JSON %q", line)
				return
			}
			s.mu.Lock()
			s.messages = append(s.messages, received{conn: n, msg: msg})
			s.mu.Unlock()
			if !s.handle(conn, msg) {
				return
			}
		}
	}
}

// received returns a copy of the messages read so far.
func (s *fakeServer) received() []received {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]received(nil), s.messages...)
}

// connections returns the number of handshakes attempted.
func (s *fakeServer) connections() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conns
}

// waitFor polls until cond holds for the received messages.
func (s *fakeServer) waitFor(t *testing.T, what string, cond func([]received) bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond(s.received()) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s; received %v", what, s.received())
}

func msgType(msg map[string]any) string { s, _ := msg["type"].(string); return s }
func msgID(msg map[string]any) string   { s, _ := msg["id"].(string); return s }

func msgPath(msg map[string]any) string {
	payload, _ := msg["payload"].(map[string]any)
	path, _ := payload["path"].(string)
	return path
}

func isAuth(msg map[string]any) bool {
	return msgType(msg) == TypeRequest && msgPath(msg) == "/auth"
}

func authToken(msg map[string]any) string {
	payload, _ := msg["payload"].(map[string]any)
	body, _ := payload["body"].(map[string]any)
	token, _ := body["token"].(string)
	return token
}

func authSuccess(id string) map[string]any {
	return map[string]any{"type": "event", "payload": map[string]any{"action": "authSuccess", "id": id}}
}

// protocolHandler answers like the production server: it authenticates,
// answers pings, acknowledges topic subscriptions, streams market events and
// answers requests. It mirrors the Python SDK's local_ws_server fixture.
func protocolHandler(c *serverConn, msg map[string]any) bool {
	id := msgID(msg)
	switch {
	case isAuth(msg):
		c.send(authSuccess(id))
	case msgType(msg) == TypePing:
		c.send(map[string]any{"type": "pong", "id": id})
	case msgType(msg) == TypeSubscribe:
		switch payload := msg["payload"].(type) {
		case map[string]any:
			if topic, ok := payload["topic"].(string); ok {
				c.send(map[string]any{"type": "subscribed", "id": id, "payload": map[string]any{
					"status": 200, "topic": topic, "params": payload["params"], "data": []any{},
				}})
			} else {
				c.send(map[string]any{"type": "event", "payload": map[string]any{
					"action": "snapshot", "id": id, "symbol": "AAPL", "type": "quote", "data": map[string]any{"bidPrice": 1},
				}})
			}
		case []any:
			c.send(
				map[string]any{"type": "event", "payload": map[string]any{"sequence": 0}},
				map[string]any{"type": "event", "payload": map[string]any{"sequence": 1}},
				map[string]any{"type": "event", "payload": map[string]any{"sequence": 2}},
			)
		}
	case msgType(msg) == TypeUnsubscribe:
		c.send(map[string]any{"type": "response", "id": id, "payload": map[string]any{"status": 200, "data": map[string]any{"unsubscribed": true}}})
	case msgType(msg) == TypeRequest:
		c.send(map[string]any{"type": "response", "id": id, "payload": map[string]any{
			"status": 200, "data": map[string]any{"ok": true, "path": msgPath(msg)},
		}})
	}
	return true
}

// testConfig returns settings that keep tests fast and keepalive quiet.
func testConfig() Config {
	cfg := DefaultConfig()
	cfg.PingInterval = time.Minute
	cfg.AuthTimeout = 2 * time.Second
	cfg.RequestTimeout = 2 * time.Second
	cfg.CloseTimeout = 2 * time.Second
	return cfg
}

// fastReconnectConfig returns settings that make keepalive and reconnects
// happen within milliseconds.
func fastReconnectConfig() Config {
	cfg := testConfig()
	cfg.PingInterval = 50 * time.Millisecond
	cfg.PongTimeout = 200 * time.Millisecond
	cfg.ReconnectInitialDelay = 10 * time.Millisecond
	cfg.ReconnectMaxDelay = 20 * time.Millisecond
	cfg.ReconnectJitter = 0
	return cfg
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// dial connects a Conn to the server with a static token.
func dial(t *testing.T, s *fakeServer, cfg Config) *Conn {
	t.Helper()
	conn, err := NewConn(s.url(), NewStaticTokenProvider("test-token"), &cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.Connect(testContext(t)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// mustJSON decodes a JSON string for comparisons.
func mustJSON(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}
