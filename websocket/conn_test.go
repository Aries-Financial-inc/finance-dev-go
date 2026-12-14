// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestResourceSubscriptionsReachServer(t *testing.T) {
	cases := []struct {
		endpoint        string
		subscribe       func(context.Context, *SDK, string) (*Conn, string, string)
		wantSubscribe   string
		wantUnsubscribe string
	}{
		{
			endpoint: "market",
			subscribe: func(ctx context.Context, sdk *SDK, url string) (*Conn, string, string) {
				stream, err := sdk.Market.Connect(ctx, WithURL(url), WithAccessToken("token"), WithConfig(testConfig()))
				if err != nil {
					t.Fatal(err)
				}
				sub, err := stream.Subscribe(ctx, MarketSubscription{Symbol: "AAPL", QuoteFields: FieldSet{"bidPrice"}})
				if err != nil {
					t.Fatal(err)
				}
				unsub, err := stream.Unsubscribe(ctx, MarketUnsubscribe{Symbol: "AAPL"})
				if err != nil {
					t.Fatal(err)
				}
				return stream.Conn, sub, unsub
			},
			wantSubscribe:   `[{"symbol":"AAPL","quoteFields":["bidPrice"]}]`,
			wantUnsubscribe: `[{"symbol":"AAPL"}]`,
		},
		{
			endpoint: "chart",
			subscribe: func(ctx context.Context, sdk *SDK, url string) (*Conn, string, string) {
				stream, err := sdk.Chart.Connect(ctx, WithURL(url), WithAccessToken("token"), WithConfig(testConfig()))
				if err != nil {
					t.Fatal(err)
				}
				sub, err := stream.Subscribe(ctx, ChartSubscription{Symbol: "AAPL", Type: ChartBars, SymbolType: "equity"})
				if err != nil {
					t.Fatal(err)
				}
				unsub, err := stream.Unsubscribe(ctx, "AAPL")
				if err != nil {
					t.Fatal(err)
				}
				return stream.Conn, sub, unsub
			},
			wantSubscribe:   `{"type":"bars","symbol":"AAPL","symbolType":"equity"}`,
			wantUnsubscribe: `{"type":"quotes","symbol":"AAPL"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.endpoint, func(t *testing.T) {
			server := newFakeServer(t, protocolHandler)
			ctx := testContext(t)
			conn, subID, unsubID := tc.subscribe(ctx, New(), server.url())
			defer conn.Close()

			// A correlated response proves the server processed both sends.
			if _, err := conn.Request(ctx, RequestPayload{Method: "GET", Path: "/barrier"}); err != nil {
				t.Fatal(err)
			}
			if subID == "" || unsubID == "" || subID == unsubID {
				t.Fatalf("ids %q %q", subID, unsubID)
			}
			got := server.received()
			if len(got) < 3 || !isAuth(got[0].msg) || authToken(got[0].msg) != "token" {
				t.Fatalf("received %v", got)
			}
			want := []map[string]any{
				{"type": "subscribe", "id": subID, "payload": mustJSON(t, tc.wantSubscribe)},
				{"type": "unsubscribe", "id": unsubID, "payload": mustJSON(t, tc.wantUnsubscribe)},
			}
			if !reflect.DeepEqual([]map[string]any{got[1].msg, got[2].msg}, want) {
				t.Fatalf("received %v, want %v", got[1:3], want)
			}
			if conn.active.len() != 0 {
				t.Fatalf("unsubscribe left active subscriptions: %v", conn.active.messages())
			}
		})
	}
}

func TestConnAuthCorrelationAndAccountAck(t *testing.T) {
	server := newFakeServer(t, protocolHandler)
	cfg := testConfig()
	conn, err := NewConn(server.url(), NewStaticTokenProvider("test-token"), &cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx := testContext(t)
	if _, err := conn.Subscribe(ctx, map[string]any{"topic": "account"}); !errors.Is(err, ErrConnectionState) {
		t.Fatalf("subscribe before connect: %v", err)
	}
	if conn.State() != StateDisconnected {
		t.Fatalf("state = %s", conn.State())
	}
	if err := conn.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if conn.State() != StateReady {
		t.Fatalf("state = %s", conn.State())
	}
	if err := conn.Connect(ctx); !errors.Is(err, ErrConnectionState) {
		t.Fatalf("second Connect: %v", err)
	}

	ack, err := conn.Exchange(ctx, TypeSubscribe, map[string]any{"topic": "account"})
	if err != nil || ack.Type != TypeSubscribed {
		t.Fatalf("ack = %+v, %v", ack, err)
	}
	response, err := conn.Request(ctx, RequestPayload{Method: "GET", Path: "/snapshot"})
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Data struct {
			OK bool `json:"ok"`
		} `json:"data"`
	}
	if err := response.DecodePayload(&payload); err != nil || !payload.Data.OK {
		t.Fatalf("response = %s, %v", response.Payload, err)
	}
	got := server.received()
	if authToken(got[0].msg) != "test-token" || msgType(got[1].msg) != TypeSubscribe {
		t.Fatalf("received %v", got)
	}
}

func TestAccountStreamSubscriptions(t *testing.T) {
	server := newFakeServer(t, protocolHandler)
	ctx := testContext(t)
	stream, err := New().Account.Connect(ctx, WithURL(server.url()), WithAccessToken("token"), WithConfig(testConfig()))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	ack, err := stream.SubscribeAccount(ctx, "ACC123")
	if err != nil || ack.Type != TypeSubscribed {
		t.Fatalf("ack = %+v, %v", ack, err)
	}
	var subscribed SubscribedPayload
	if err := ack.DecodePayload(&subscribed); err != nil || subscribed.Topic != TopicAccount || subscribed.Status != 200 {
		t.Fatalf("subscribed = %+v, %v", subscribed, err)
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := stream.SubscribePnl(ctx, PnlSubscription{AccountID: "ACC123", StartTime: start, Interval: PnlInterval5m}); err != nil {
		t.Fatal(err)
	}
	if _, err := stream.SubscribePnl(ctx, PnlSubscription{AccountID: "ACC123", StartTime: start, Interval: "7m"}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid interval: %v", err)
	}
	if _, err := stream.SubscribeWatchlist(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := stream.SubscribeNews(ctx, NewsSubscription{Symbols: []string{"AAPL"}}); err != nil {
		t.Fatal(err)
	}
	if stream.active.len() != 4 {
		t.Fatalf("active = %v", stream.active.messages())
	}
	if _, err := stream.UnsubscribePnl(ctx, "ACC123"); err != nil {
		t.Fatal(err)
	}
	if _, err := stream.UnsubscribeNews(ctx); err != nil {
		t.Fatal(err)
	}

	var sent []any
	for _, r := range server.received()[1:] {
		sent = append(sent, map[string]any{"type": r.msg["type"], "payload": r.msg["payload"]})
	}
	want := mustJSON(t, `[
		{"type":"subscribe","payload":{"topic":"account","params":{"accountId":"ACC123"}}},
		{"type":"subscribe","payload":{"topic":"pnl","params":{"accountId":"ACC123","startTime":"2026-01-01T00:00:00Z","interval":"5m"}}},
		{"type":"subscribe","payload":{"topic":"watchlist"}},
		{"type":"subscribe","payload":{"topic":"news","params":{"symbols":["AAPL"]}}},
		{"type":"unsubscribe","payload":{"topic":"pnl","params":{"accountId":"ACC123"}}},
		{"type":"unsubscribe","payload":{"topic":"news"}}
	]`)
	if !reflect.DeepEqual(sent, want) {
		t.Fatalf("sent %v\nwant %v", sent, want)
	}
	var remaining []any
	for _, message := range stream.active.messages() {
		remaining = append(remaining, message["payload"].(map[string]any)["topic"])
	}
	if !reflect.DeepEqual(remaining, []any{"account", "watchlist"}) {
		t.Fatalf("remaining topics %v", remaining)
	}
}

func TestMarketOptionRequestHelpers(t *testing.T) {
	server := newFakeServer(t, protocolHandler)
	ctx := testContext(t)
	stream, err := New().Market.Connect(ctx, WithURL(server.url()), WithAccessToken("token"), WithConfig(testConfig()))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if _, err := stream.GetOptionExpiryDates(ctx, "AAPL"); err != nil {
		t.Fatal(err)
	}
	if _, err := stream.GetOptionContractSymbols(ctx, "AAPL", "2026-01-16"); err != nil {
		t.Fatal(err)
	}
	got := server.received()
	if msgPath(got[1].msg) != "/options/AAPL/expiry-dates" || msgPath(got[2].msg) != "/options/AAPL/contracts/2026-01-16" {
		t.Fatalf("received %v", got)
	}
	if _, err := stream.Subscribe(ctx); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("empty subscribe: %v", err)
	}
}

func TestDuplicateSubscriptionIsNotResent(t *testing.T) {
	server := newFakeServer(t, protocolHandler)
	conn := dial(t, server, testConfig())
	ctx := testContext(t)
	stream := &ChartStream{conn}
	first, err := stream.Subscribe(ctx, ChartSubscription{Symbol: "AAPL"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := stream.Subscribe(ctx, ChartSubscription{Symbol: "AAPL", Type: ChartQuotes})
	if err != nil || second != first {
		t.Fatalf("second = %q, %v; want %q", second, err, first)
	}
	if _, err := conn.Request(ctx, RequestPayload{Method: "GET", Path: "/barrier"}); err != nil {
		t.Fatal(err)
	}
	subscribes := 0
	for _, r := range server.received() {
		if msgType(r.msg) == TypeSubscribe {
			subscribes++
		}
	}
	if subscribes != 1 {
		t.Fatalf("sent %d subscribes, want 1", subscribes)
	}
}

func TestEventsAreDeliveredInOrderAndUnknownTypesPreserved(t *testing.T) {
	server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
		if isAuth(msg) {
			c.send(authSuccess(msgID(msg)))
			c.sendRaw("{\"type\":\"event\",\"payload\":{\"n\":1}}\n{\"type\":\"future\",\"x\":2}\n{\"type\":\"subscribed\",\"payload\":{\"topic\":\"late\"}}")
		}
		return true
	})
	conn := dial(t, server, testConfig())
	ctx := testContext(t)

	first, err := conn.Next(ctx)
	if err != nil || first.Type != TypeEvent || string(first.Payload) != `{"n":1}` {
		t.Fatalf("first = %+v, %v", first, err)
	}
	second, _ := conn.Next(ctx)
	if second.Known() || string(second.Raw) != `{"type":"future","x":2}` {
		t.Fatalf("second = %+v", second)
	}
	third, _ := conn.Next(ctx)
	if third.Type != TypeSubscribed {
		t.Fatalf("uncorrelated acknowledgement not delivered: %+v", third)
	}
}

func TestBackpressureFailsTheStreamAfterQueuedEvents(t *testing.T) {
	server := newFakeServer(t, protocolHandler)
	cfg := testConfig()
	cfg.IncomingQueueSize = 1
	conn := dial(t, server, cfg)
	ctx := testContext(t)
	if _, err := conn.Subscribe(ctx, []any{map[string]any{"symbol": "AAPL"}}); err != nil {
		t.Fatal(err)
	}
	<-conn.Done()

	message, err := conn.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct{ Sequence int }
	if err := message.DecodePayload(&payload); err != nil || payload.Sequence != 0 {
		t.Fatalf("payload = %s", message.Payload)
	}
	if _, err := conn.Next(ctx); !errors.Is(err, ErrBackpressure) {
		t.Fatalf("err = %v, want ErrBackpressure", err)
	}
	if _, err := conn.Next(ctx); !errors.Is(err, io.EOF) {
		t.Fatalf("err after terminal = %v, want io.EOF", err)
	}
	if conn.State() != StateFailed || !errors.Is(conn.Err(), ErrBackpressure) {
		t.Fatalf("state = %s, err = %v", conn.State(), conn.Err())
	}
	if _, err := conn.Subscribe(ctx, []any{"x"}); !errors.Is(err, ErrConnectionState) {
		t.Fatalf("subscribe on failed stream: %v", err)
	}
}

func TestRequestErrorResponse(t *testing.T) {
	server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
		switch {
		case isAuth(msg):
			c.send(authSuccess(msgID(msg)))
		case msgPath(msg) == "/missing":
			c.send(map[string]any{"type": "response", "id": msgID(msg), "payload": map[string]any{
				"status": 404, "code": "NOT_FOUND", "message": "no such thing token=leaked",
			}})
		default:
			c.send(map[string]any{"type": "event", "payload": map[string]any{"action": "error", "id": msgID(msg), "error": "bad symbol"}})
		}
		return true
	})
	conn := dial(t, server, testConfig())
	ctx := testContext(t)

	_, err := conn.Request(ctx, RequestPayload{Method: "GET", Path: "/missing"})
	var requestErr *RequestError
	if !errors.As(err, &requestErr) || !errors.Is(err, ErrRequest) {
		t.Fatalf("err = %v", err)
	}
	if requestErr.Status != 404 || requestErr.Code != "NOT_FOUND" || requestErr.RequestID == "" || strings.Contains(requestErr.Message, "leaked") {
		t.Fatalf("request error = %+v", requestErr)
	}

	_, err = conn.Exchange(ctx, TypeSubscribe, map[string]any{"topic": "x"})
	if !errors.As(err, &requestErr) || requestErr.Message != "bad symbol" {
		t.Fatalf("action error = %v", err)
	}
	if conn.State() != StateReady {
		t.Fatalf("a request error must not fail the stream; state = %s", conn.State())
	}
}

func TestRequestTimesOut(t *testing.T) {
	server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
		if isAuth(msg) {
			c.send(authSuccess(msgID(msg)))
		}
		return true
	})
	cfg := testConfig()
	cfg.RequestTimeout = 50 * time.Millisecond
	conn := dial(t, server, cfg)
	_, err := conn.Request(testContext(t), RequestPayload{Method: "GET", Path: "/slow"})
	if !errors.Is(err, ErrConnection) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
	conn.mu.Lock()
	pending := len(conn.pending)
	conn.mu.Unlock()
	if pending != 0 {
		t.Fatalf("%d pending requests leaked", pending)
	}
}

func TestConnectFailures(t *testing.T) {
	t.Run("auth rejected", func(t *testing.T) {
		server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
			c.send(map[string]any{"type": "event", "payload": map[string]any{"action": "error", "id": msgID(msg), "status": 401, "error": "invalid token"}})
			return true
		})
		assertConnectFails(t, server.url(), testConfig(), ErrAuthentication, "rejected")
	})
	t.Run("auth answered without success", func(t *testing.T) {
		server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
			c.send(map[string]any{"type": "event", "payload": map[string]any{"action": "authFailed", "id": msgID(msg)}})
			return true
		})
		assertConnectFails(t, server.url(), testConfig(), ErrAuthentication, "rejected")
	})
	t.Run("auth timeout", func(t *testing.T) {
		server := newFakeServer(t, func(*serverConn, map[string]any) bool { return true })
		cfg := testConfig()
		cfg.AuthTimeout = 50 * time.Millisecond
		assertConnectFails(t, server.url(), cfg, ErrAuthentication, "timed out")
	})
	t.Run("server closes during auth", func(t *testing.T) {
		server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool { c.close(); return false })
		assertConnectFails(t, server.url(), testConfig(), ErrConnection, "")
	})
	t.Run("handshake refused", func(t *testing.T) {
		server := newFakeServer(t, protocolHandler)
		server.reject = func(int) bool { return true }
		assertConnectFails(t, server.url(), testConfig(), ErrConnection, "")
	})
	t.Run("token provider error", func(t *testing.T) {
		server := newFakeServer(t, protocolHandler)
		cfg := testConfig()
		provider := TokenProviderFunc(func(context.Context) (string, error) { return "", errors.New("vault down") })
		conn, _ := NewConn(server.url(), provider, &cfg)
		if err := conn.Connect(testContext(t)); !errors.Is(err, ErrAuthentication) {
			t.Fatalf("err = %v", err)
		}
	})
}

func assertConnectFails(t *testing.T, url string, cfg Config, want error, text string) {
	t.Helper()
	conn, err := NewConn(url, NewStaticTokenProvider("token"), &cfg)
	if err != nil {
		t.Fatal(err)
	}
	err = conn.Connect(testContext(t))
	if !errors.Is(err, want) || !strings.Contains(err.Error(), text) {
		t.Fatalf("err = %v, want %v containing %q", err, want, text)
	}
	if conn.State() != StateClosed {
		t.Fatalf("state = %s, want CLOSED", conn.State())
	}
}

func TestMutuallyExclusiveCredentials(t *testing.T) {
	ctx := testContext(t)
	sdk := New()
	if _, err := sdk.Market.Connect(ctx, WithAccessToken("one"), WithTokenProvider(NewStaticTokenProvider("two"))); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("both: %v", err)
	}
	if _, err := sdk.Market.Connect(ctx, WithAccessToken("")); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("empty token: %v", err)
	}
	if _, err := sdk.Market.Connect(ctx); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("no credentials: %v", err)
	}
}

func TestRefreshAuthUsesAFreshToken(t *testing.T) {
	server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
		switch {
		case isAuth(msg):
			c.send(authSuccess(msgID(msg)))
		case msgType(msg) == TypeRequest:
			c.send(map[string]any{"type": "event", "payload": map[string]any{"action": "refreshAuth"}})
		}
		return true
	})
	var calls atomic.Int32
	provider := TokenProviderFunc(func(context.Context) (string, error) {
		return []string{"first", "second"}[min(calls.Add(1)-1, 1)], nil
	})
	cfg := testConfig()
	conn, _ := NewConn(server.url(), provider, &cfg)
	if err := conn.Connect(testContext(t)); err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	go func() { _, _ = conn.Request(context.Background(), RequestPayload{Method: "GET", Path: "/trigger"}) }()
	server.waitFor(t, "a second auth request", func(got []received) bool {
		var tokens []string
		for _, r := range got {
			if isAuth(r.msg) {
				tokens = append(tokens, authToken(r.msg))
			}
		}
		return reflect.DeepEqual(tokens, []string{"first", "second"})
	})
	time.Sleep(20 * time.Millisecond)
	if conn.State() != StateReady {
		t.Fatalf("state = %s", conn.State())
	}
}

func TestRejectedRefreshFailsTheStream(t *testing.T) {
	auths := 0
	server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
		if isAuth(msg) {
			auths++
			if auths == 1 {
				c.send(authSuccess(msgID(msg)), map[string]any{"type": "event", "payload": map[string]any{"action": "refreshAuth"}})
			} else {
				c.send(map[string]any{"type": "event", "payload": map[string]any{"action": "error", "id": msgID(msg), "error": "expired"}})
			}
		}
		return true
	})
	conn := dial(t, server, testConfig())
	if _, err := conn.Next(testContext(t)); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("err = %v", err)
	}
	if conn.State() != StateFailed {
		t.Fatalf("state = %s", conn.State())
	}
}

func TestServerAuthActionsAreTerminal(t *testing.T) {
	for _, action := range []string{"authRequired", "authTimeout"} {
		t.Run(action, func(t *testing.T) {
			server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
				if isAuth(msg) {
					c.send(authSuccess(msgID(msg)))
				} else {
					c.send(map[string]any{"type": "event", "payload": map[string]any{"action": action, "error": "please authenticate"}})
				}
				return true
			})
			conn := dial(t, server, fastReconnectConfig())
			if _, err := conn.Subscribe(testContext(t), map[string]any{"topic": "x"}); err != nil {
				t.Fatal(err)
			}
			_, err := conn.Next(testContext(t))
			if !errors.Is(err, ErrAuthentication) || !strings.Contains(err.Error(), "please authenticate") {
				t.Fatalf("err = %v", err)
			}
			if server.connections() != 1 {
				t.Fatalf("reconnected %d times after a terminal auth action", server.connections()-1)
			}
		})
	}
}

func TestProtocolErrorIsTerminal(t *testing.T) {
	server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
		if isAuth(msg) {
			c.send(authSuccess(msgID(msg)))
			c.sendRaw("{not json")
		}
		return true
	})
	conn := dial(t, server, fastReconnectConfig())
	if _, err := conn.Next(testContext(t)); !errors.Is(err, ErrProtocol) {
		t.Fatalf("err = %v", err)
	}
	if server.connections() != 1 {
		t.Fatal("reconnected after a protocol error")
	}
}

func TestCloseFailsPendingRequestsAndIsIdempotent(t *testing.T) {
	server := newFakeServer(t, func(c *serverConn, msg map[string]any) bool {
		if isAuth(msg) {
			c.send(authSuccess(msgID(msg)))
		}
		return true
	})
	conn := dial(t, server, testConfig())
	ctx := testContext(t)

	errs := make(chan error, 1)
	go func() {
		_, err := conn.Request(ctx, RequestPayload{Method: "GET", Path: "/never"})
		errs <- err
	}()
	server.waitFor(t, "the request", func(got []received) bool { return len(got) == 2 })

	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-errs; !errors.Is(err, ErrConnection) {
		t.Fatalf("pending request err = %v", err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
	if conn.State() != StateClosed || conn.Err() != nil {
		t.Fatalf("state = %s, err = %v", conn.State(), conn.Err())
	}
	if _, err := conn.Next(ctx); !errors.Is(err, io.EOF) {
		t.Fatalf("Next after close = %v", err)
	}
	if _, err := conn.Request(ctx, RequestPayload{Method: "GET", Path: "/"}); !errors.Is(err, ErrConnectionState) {
		t.Fatalf("request after close = %v", err)
	}
}

func TestAllYieldsEventsUntilClose(t *testing.T) {
	server := newFakeServer(t, protocolHandler)
	conn := dial(t, server, testConfig())
	ctx := testContext(t)
	if _, err := conn.Subscribe(ctx, []any{map[string]any{"symbol": "AAPL"}}); err != nil {
		t.Fatal(err)
	}
	var sequences []int
	for message, err := range conn.All(ctx) {
		if err != nil {
			t.Fatal(err)
		}
		var payload struct{ Sequence int }
		_ = message.DecodePayload(&payload)
		sequences = append(sequences, payload.Sequence)
		if len(sequences) == 3 {
			go conn.Close()
		}
	}
	if !reflect.DeepEqual(sequences, []int{0, 1, 2}) {
		t.Fatalf("sequences = %v", sequences)
	}
}

func TestNextHonoursContext(t *testing.T) {
	server := newFakeServer(t, protocolHandler)
	conn := dial(t, server, testConfig())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := conn.Next(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
	if conn.State() != StateReady {
		t.Fatal("a Next timeout must not affect the connection")
	}
}
