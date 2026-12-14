// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"reflect"
	"testing"
)

// activeFrom builds an active set from subscribe messages given as JSON.
func activeFrom(t *testing.T, subscriptions ...string) *activeSet {
	t.Helper()
	active := newActiveSet()
	for _, raw := range subscriptions {
		message := mustJSON(t, raw).(map[string]any)
		active.put(subscriptionKey(message), message)
	}
	return active
}

func payloads(active *activeSet) []any {
	var out []any
	for _, message := range active.messages() {
		out = append(out, message["payload"])
	}
	return out
}

func TestSubscriptionKeyIgnoresIDAndKeyOrder(t *testing.T) {
	a := mustJSON(t, `{"type":"subscribe","id":"1","payload":[{"symbol":"A","quoteFields":["x"]}]}`).(map[string]any)
	b := mustJSON(t, `{"id":"2","payload":[{"quoteFields":["x"],"symbol":"A"}],"type":"subscribe"}`).(map[string]any)
	if subscriptionKey(a) != subscriptionKey(b) {
		t.Fatalf("%s != %s", subscriptionKey(a), subscriptionKey(b))
	}
}

func TestApplyUnsubscribe(t *testing.T) {
	cases := []struct {
		name        string
		active      []string
		unsubscribe string
		want        string // JSON array of the remaining payloads
	}{
		{
			name:        "full removal by object",
			active:      []string{`{"type":"subscribe","id":"1","payload":[{"symbol":"AAPL","quoteFields":["bidPrice"]},{"symbol":"MSFT"}]}`},
			unsubscribe: `{"type":"unsubscribe","payload":[{"symbol":"AAPL"}]}`,
			want:        `[[{"symbol":"MSFT"}]]`,
		},
		{
			name:        "full removal by string",
			active:      []string{`{"type":"subscribe","id":"1","payload":[{"symbol":"AAPL"}]}`},
			unsubscribe: `{"type":"unsubscribe","payload":["AAPL"]}`,
			want:        `null`,
		},
		{
			name:        "field-level removal keeps remaining fields",
			active:      []string{`{"type":"subscribe","id":"1","payload":[{"symbol":"AAPL","quoteFields":["bidPrice","askPrice"],"tradeFields":"*"}]}`},
			unsubscribe: `{"type":"unsubscribe","payload":[{"symbol":"AAPL","quoteFields":["bidPrice"]}]}`,
			want:        `[[{"symbol":"AAPL","quoteFields":["askPrice"],"tradeFields":"*"}]]`,
		},
		{
			name:        "removing the last field drops the list",
			active:      []string{`{"type":"subscribe","id":"1","payload":[{"symbol":"AAPL","quoteFields":["bidPrice"],"level2":true}]}`},
			unsubscribe: `{"type":"unsubscribe","payload":[{"symbol":"AAPL","quoteFields":["bidPrice"]}]}`,
			want:        `[[{"symbol":"AAPL","level2":true}]]`,
		},
		{
			name:        "stream flags remove whole streams",
			active:      []string{`{"type":"subscribe","id":"1","payload":[{"symbol":"AAPL","quoteFields":"*","tradeFields":"*","timeAndSales":true,"timeAndSalesFields":["price"]}]}`},
			unsubscribe: `{"type":"unsubscribe","payload":[{"symbol":"AAPL","quote":true,"timeAndSales":true}]}`,
			want:        `[[{"symbol":"AAPL","tradeFields":"*"}]]`,
		},
		{
			name:        "removing every stream drops the subscription",
			active:      []string{`{"type":"subscribe","id":"1","payload":[{"symbol":"AAPL","quoteFields":"*","greeksFields":["delta"]}]}`},
			unsubscribe: `{"type":"unsubscribe","payload":[{"symbol":"AAPL","quote":true,"greeks":true}]}`,
			want:        `null`,
		},
		{
			name: "chart removal ignores the data type",
			active: []string{
				`{"type":"subscribe","id":"1","payload":{"type":"bars","symbol":"AAPL","symbolType":"equity"}}`,
				`{"type":"subscribe","id":"2","payload":{"type":"quotes","symbol":"MSFT"}}`,
			},
			unsubscribe: `{"type":"unsubscribe","payload":{"type":"quotes","symbol":"AAPL"}}`,
			want:        `[{"type":"quotes","symbol":"MSFT"}]`,
		},
		{
			name:        "other symbols and topics are untouched",
			active:      []string{`{"type":"subscribe","id":"1","payload":{"topic":"watchlist"}}`},
			unsubscribe: `{"type":"unsubscribe","payload":["AAPL"]}`,
			want:        `[{"topic":"watchlist"}]`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			active := activeFrom(t, tc.active...)
			active.applyUnsubscribe(mustJSON(t, tc.unsubscribe).(map[string]any))
			got := payloads(active)
			want, _ := mustJSON(t, tc.want).([]any)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("remaining %v, want %v", got, want)
			}
			for _, message := range active.messages() {
				if !active.has(subscriptionKey(message)) {
					t.Fatalf("subscription stored under a stale key: %v", message)
				}
			}
		})
	}
}

func TestRemoveTopicMatchesParams(t *testing.T) {
	active := activeFrom(t,
		`{"type":"subscribe","id":"1","payload":{"topic":"account","params":{"accountId":"A"}}}`,
		`{"type":"subscribe","id":"2","payload":{"topic":"account","params":{"accountId":"B"}}}`,
		`{"type":"subscribe","id":"3","payload":{"topic":"pnl","params":{"accountId":"A","interval":"1m","startTime":"2026-01-01T00:00:00Z"}}}`,
		`{"type":"subscribe","id":"4","payload":{"topic":"watchlist"}}`,
	)
	active.removeTopic(TopicAccount, map[string]any{"accountId": "A"})
	active.removeTopic(TopicPnl, map[string]any{"accountId": "A"})
	want := []any{
		mustJSON(t, `{"topic":"account","params":{"accountId":"B"}}`),
		mustJSON(t, `{"topic":"watchlist"}`),
	}
	if got := payloads(active); !reflect.DeepEqual(got, want) {
		t.Fatalf("remaining %v", got)
	}
	active.removeTopic(TopicWatchlist, nil)
	if active.len() != 1 {
		t.Fatalf("watchlist not removed: %v", payloads(active))
	}
}
