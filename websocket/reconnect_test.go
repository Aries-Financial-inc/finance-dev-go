// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

// expiringHandler expires the session of the first connection on its first
// ping, like the Python SDK's reconnecting_ws_server fixture, and behaves
// normally on later connections.
func expiringHandler(c *serverConn, msg map[string]any) bool {
	if c.n == 1 && msgType(msg) == TypePing {
		c.send(map[string]any{"type": "event", "payload": map[string]any{"action": "authExpired", "id": "system"}})
		c.close()
		return false
	}
	return protocolHandler(c, msg)
}

func countReplayed(got []received, messageType string) int {
	n := 0
	for _, r := range got {
		if r.conn > 1 && msgType(r.msg) == messageType {
			n++
		}
	}
	return n
}

func TestReauthenticatesAndReplaysActiveSubscriptions(t *testing.T) {
	server := newFakeServer(t, expiringHandler)
	conn := dial(t, server, fastReconnectConfig())
	ctx := testContext(t)
	stream := &AccountStream{conn}
	if _, err := stream.SubscribeWatchlist(ctx); err != nil {
		t.Fatal(err)
	}

	server.waitFor(t, "a replayed subscription", func(got []received) bool {
		return countReplayed(got, TypeSubscribe) > 0
	})
	time.Sleep(150 * time.Millisecond) // let keepalive run on the new session
	got := server.received()
	if n := countReplayed(got, TypeSubscribe); n != 1 {
		t.Fatalf("replayed %d subscriptions, want 1: %v", n, got)
	}
	var reauth bool
	for _, r := range got {
		if r.conn == 2 && isAuth(r.msg) {
			reauth = true
		}
	}
	if !reauth || conn.State() != StateReady {
		t.Fatalf("reauthenticated = %v, state = %s", reauth, conn.State())
	}
	if _, err := stream.SubscribeNews(ctx, NewsSubscription{}); err != nil {
		t.Fatalf("stream unusable after reconnect: %v", err)
	}
}

func TestReplayReflectsUnsubscribes(t *testing.T) {
	server := newFakeServer(t, expiringHandler)
	cfg := fastReconnectConfig()
	cfg.PingInterval = 300 * time.Millisecond // subscribe before the first ping
	conn := dial(t, server, cfg)
	ctx := testContext(t)
	stream := &MarketStream{conn}
	if _, err := stream.Subscribe(ctx,
		MarketSubscription{Symbol: "AAPL", QuoteFields: AllFields},
		MarketSubscription{Symbol: "MSFT", QuoteFields: FieldSet{"bidPrice", "askPrice"}},
	); err != nil {
		t.Fatal(err)
	}
	if _, err := stream.Unsubscribe(ctx, MarketUnsubscribe{Symbol: "MSFT", QuoteFields: []string{"askPrice"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := stream.UnsubscribeSymbols(ctx, "AAPL"); err != nil {
		t.Fatal(err)
	}

	server.waitFor(t, "a replayed subscription", func(got []received) bool {
		return countReplayed(got, TypeSubscribe) > 0
	})
	for _, r := range server.received() {
		if r.conn > 1 && msgType(r.msg) == TypeSubscribe {
			want := mustJSON(t, `[{"symbol":"MSFT","quoteFields":["bidPrice"]}]`)
			if !reflect.DeepEqual(r.msg["payload"], want) {
				t.Fatalf("replayed %v, want %v", r.msg["payload"], want)
			}
		}
	}
	if countReplayed(server.received(), TypeUnsubscribe) != 0 {
		t.Fatal("unsubscribes must not be replayed")
	}
}

func TestReplayCanBeDisabled(t *testing.T) {
	server := newFakeServer(t, expiringHandler)
	cfg := fastReconnectConfig()
	cfg.ReplaySubscriptions = false
	conn := dial(t, server, cfg)
	if _, err := (&AccountStream{conn}).SubscribeWatchlist(testContext(t)); err != nil {
		t.Fatal(err)
	}
	server.waitFor(t, "reauthentication", func(got []received) bool {
		for _, r := range got {
			if r.conn == 2 && isAuth(r.msg) {
				return true
			}
		}
		return false
	})
	time.Sleep(100 * time.Millisecond)
	if n := countReplayed(server.received(), TypeSubscribe); n != 0 {
		t.Fatalf("replayed %d subscriptions with replay disabled", n)
	}
}

func TestMissingPongTriggersReconnect(t *testing.T) {
	server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
		if c.n == 1 && msgType(msg) == TypePing {
			return true // never answer: the client must give up and reconnect
		}
		return protocolHandler(c, msg)
	})
	conn := dial(t, server, fastReconnectConfig())
	server.waitFor(t, "a second connection", func([]received) bool { return server.connections() >= 2 })
	server.waitFor(t, "reauthentication", func(got []received) bool {
		for _, r := range got {
			if r.conn == 2 && isAuth(r.msg) {
				return true
			}
		}
		return false
	})
	deadline := time.Now().Add(2 * time.Second)
	for conn.State() != StateReady && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if conn.State() != StateReady {
		t.Fatalf("state = %s", conn.State())
	}
}

func TestDisconnectWithoutReconnectIsTerminal(t *testing.T) {
	cases := map[string]struct {
		handler handlerFunc
		want    error
	}{
		"session expired": {expiringHandler, ErrAuthentication},
		"socket closed": {func(c *serverConn, msg map[string]any) bool {
			if msgType(msg) == TypePing {
				c.close()
				return false
			}
			return protocolHandler(c, msg)
		}, ErrConnection},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			server := newFakeServer(t, tc.handler)
			cfg := fastReconnectConfig()
			cfg.Reconnect = false
			conn := dial(t, server, cfg)
			if _, err := conn.Next(testContext(t)); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if conn.State() != StateFailed || server.connections() != 1 {
				t.Fatalf("state = %s, connections = %d", conn.State(), server.connections())
			}
		})
	}
}

func TestReconnectAttemptsAreBounded(t *testing.T) {
	server := newFakeServer(t, expiringHandler)
	server.reject = func(n int) bool { return n > 1 }
	cfg := fastReconnectConfig()
	cfg.ReconnectMaxAttempts = 3
	conn := dial(t, server, cfg)

	_, err := conn.Next(testContext(t))
	if !errors.Is(err, ErrReconnectExhausted) || !errors.Is(err, ErrConnection) {
		t.Fatalf("err = %v, want ErrReconnectExhausted", err)
	}
	if got := server.connections(); got != 4 {
		t.Fatalf("%d handshakes, want 1 + 3 attempts", got)
	}
}

func TestRejectedReauthenticationIsTerminal(t *testing.T) {
	server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
		if c.n > 1 && isAuth(msg) {
			c.send(map[string]any{"type": "event", "payload": map[string]any{"action": "error", "id": msgID(msg), "status": 401}})
			return true
		}
		return expiringHandler(c, msg)
	})
	conn := dial(t, server, fastReconnectConfig())
	if _, err := conn.Next(testContext(t)); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("err = %v", err)
	}
	if got := server.connections(); got != 2 {
		t.Fatalf("%d handshakes, want 2: a rejected token must not be retried", got)
	}
}

func TestCloseDuringReconnectStopsRetrying(t *testing.T) {
	server := newFakeServer(t, expiringHandler)
	server.reject = func(n int) bool { return n > 1 }
	cfg := fastReconnectConfig()
	cfg.ReconnectInitialDelay = 50 * time.Millisecond
	cfg.ReconnectMaxDelay = time.Second
	conn := dial(t, server, cfg)

	deadline := time.Now().Add(2 * time.Second)
	for conn.State() != StateReconnecting && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if conn.State() != StateReconnecting {
		t.Fatalf("state = %s, want RECONNECTING", conn.State())
	}
	start := time.Now()
	_ = conn.Close()
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Close took %v during reconnect", elapsed)
	}
	attempts := server.connections()
	time.Sleep(300 * time.Millisecond)
	if server.connections() != attempts || conn.State() != StateClosed || conn.Err() != nil {
		t.Fatalf("connections %d -> %d, state %s, err %v", attempts, server.connections(), conn.State(), conn.Err())
	}
}
