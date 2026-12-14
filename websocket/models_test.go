// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestOfficialExamplesDecode(t *testing.T) {
	for name, count := range map[string]int{"market.json": 3, "chart.json": 1, "account.json": 3} {
		messages, err := decodeFrame(readFixture(t, name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(messages) != count {
			t.Fatalf("%s: %d messages, want %d", name, len(messages), count)
		}
	}
}

func TestMarketFixturePayloadsDecodeIntoTypedData(t *testing.T) {
	messages, _ := decodeFrame(readFixture(t, "market.json"))
	var event MarketEvent
	if err := messages[0].DecodePayload(&event); err != nil {
		t.Fatal(err)
	}
	if event.Action != ActionSnapshot || event.Type != MarketEventQuote || event.Symbol != "AAPL" || event.ID != "sub-2" {
		t.Fatalf("event = %+v", event)
	}
	quote, err := event.Quote()
	if err != nil || *quote.BidPrice != 189.94 || *quote.AskPrice != 189.96 {
		t.Fatalf("quote = %+v, %v", quote, err)
	}

	if err := messages[2].DecodePayload(&event); err != nil {
		t.Fatal(err)
	}
	level2, err := event.Level2()
	if err != nil || level2.OrderBook != "bid|100|189.94" {
		t.Fatalf("level2 = %+v, %v", level2, err)
	}
	if row := ParseLevel2Row(level2.OrderBook.(string), "|"); !reflect.DeepEqual(row, []string{"bid", "100", "189.94"}) {
		t.Fatalf("row = %v", row)
	}
	if row := ParseLevel2Row("a,b", ""); len(row) != 2 {
		t.Fatalf("default separator row = %v", row)
	}
}

func TestChartFixtureUsesDescriptiveNames(t *testing.T) {
	messages, _ := decodeFrame(readFixture(t, "chart.json"))
	var event ChartEvent
	if err := messages[0].DecodePayload(&event); err != nil {
		t.Fatal(err)
	}
	data, err := event.ChartData()
	if err != nil {
		t.Fatal(err)
	}
	values := data.Quote.Values
	if *data.IsDelayed || *data.Quote.Name != "AAPL" || *values.Change != 4.77 || *values.LastPrice != 269.35 ||
		*values.PreviousClosePrice != 264.58 || *values.ShortName != "AAPL" {
		t.Fatalf("quote = %+v %+v", data.Quote, values)
	}
	if *data.Trade.Timestamp != 1771871819 || *data.Trade.Volume != 100 {
		t.Fatalf("trade = %+v", data.Trade)
	}
}

func TestTradingViewShortFormFieldsAreDescriptive(t *testing.T) {
	var quote TradingViewQuote
	if err := json.Unmarshal([]byte(`{"s":"ok","n":"AAPL","v":{"ch":2,"lp":10,"short_name":"Apple"}}`), &quote); err != nil {
		t.Fatal(err)
	}
	if *quote.Values.Change != 2 || *quote.Values.LastPrice != 10 || *quote.Values.ShortName != "Apple" {
		t.Fatalf("quote = %+v", quote.Values)
	}
}

func TestAccountFixtureDecodes(t *testing.T) {
	messages, _ := decodeFrame(readFixture(t, "account.json"))

	var ack SubscribedPayload
	if err := messages[0].DecodePayload(&ack); err != nil {
		t.Fatal(err)
	}
	snapshot, err := ack.AccountSnapshot()
	if err != nil || ack.Status != 200 || ack.Topic != TopicAccount || snapshot.Account["accountNumber"] != "ACC123456" {
		t.Fatalf("ack = %+v, snapshot = %+v, err = %v", ack, snapshot, err)
	}
	if snapshot.Positions == nil || snapshot.OrdersV2 == nil {
		t.Fatalf("empty arrays decoded as nil: %+v", snapshot)
	}

	var event AccountEvent
	if err := messages[1].DecodePayload(&event); err != nil {
		t.Fatal(err)
	}
	if event.Name != "account.balance.apex" || event.Target != "account:ACC123456" || event.Data["fullyPaidUnsettledFunds"] != "1250.00" {
		t.Fatalf("event = %+v", event)
	}

	var topic TopicEvent
	if err := messages[2].DecodePayload(&topic); err != nil {
		t.Fatal(err)
	}
	if topic.Topic != TopicWatchlist || len(topic.Data) != 1 || topic.Data[0]["name"] != "Core holdings" {
		t.Fatalf("topic = %+v", topic)
	}
}

func TestSubscriptionFieldsMatchWireFormat(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{MarketSubscription{Symbol: "AAPL", SymbolType: "equity", TimeAndSales: true},
			`{"symbol":"AAPL","symbolType":"equity","timeAndSales":true}`},
		{MarketSubscription{Symbol: "AAPL", QuoteFields: AllFields, TradeFields: AllFields, TimeAndSales: true},
			`{"symbol":"AAPL","quoteFields":"*","tradeFields":"*","timeAndSales":true}`},
		{MarketSubscription{Symbol: "AAPL", QuoteFields: FieldSet{"bidPrice", "askPrice"}, Extra: Extra{"futureFlag": true}},
			`{"symbol":"AAPL","quoteFields":["bidPrice","askPrice"],"futureFlag":true}`},
		{MarketUnsubscribe{Symbol: "AAPL", Quote: true, TradeFields: []string{"price"}},
			`{"symbol":"AAPL","quote":true,"tradeFields":["price"]}`},
		{ChartSubscription{Symbol: "SPY", SymbolType: "option"}, `{"type":"quotes","symbol":"SPY","symbolType":"option"}`},
		{ChartSubscription{Symbol: "SPY", Type: ChartBars}, `{"type":"bars","symbol":"SPY"}`},
	}
	for _, tc := range cases {
		encoded, err := json.Marshal(tc.value)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(mustJSON(t, string(encoded)), mustJSON(t, tc.want)) {
			t.Errorf("%T encoded %s, want %s", tc.value, encoded, tc.want)
		}
	}
}

func TestFieldSetDecodesWildcardAndList(t *testing.T) {
	var sub MarketSubscription
	if err := json.Unmarshal([]byte(`{"symbol":"A","quoteFields":"*","tradeFields":["price"]}`), &sub); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sub.QuoteFields, AllFields) || !reflect.DeepEqual(sub.TradeFields, FieldSet{"price"}) {
		t.Fatalf("sub = %+v", sub)
	}
}

func TestMarketDataHelpersPreservePartialUpdatesAndUnknownFields(t *testing.T) {
	cases := []struct {
		name   string
		data   string
		decode func([]byte) (any, error)
		check  func(any) bool
	}{
		{"quote", `{"bidPrice":189.94,"quoteTimestamp":1701450000000}`,
			func(b []byte) (any, error) { var v QuoteData; err := json.Unmarshal(b, &v); return v, err },
			func(v any) bool {
				q := v.(QuoteData)
				return *q.BidPrice == 189.94 && *q.QuoteTimestamp == 1701450000000 && q.AskPrice == nil
			}},
		{"trade", `{"lastPrice":189.95,"totalVolume":100}`,
			func(b []byte) (any, error) { var v TradeData; err := json.Unmarshal(b, &v); return v, err },
			func(v any) bool { return *v.(TradeData).TotalVolume == 100 }},
		{"time and sales", `{"price":"189.95","tradeSeq":"123"}`,
			func(b []byte) (any, error) { var v TimeAndSalesData; err := json.Unmarshal(b, &v); return v, err },
			func(v any) bool { return *v.(TimeAndSalesData).TradeSeq == "123" }},
		{"greeks", `{"delta":0.5}`,
			func(b []byte) (any, error) { var v GreeksData; err := json.Unmarshal(b, &v); return v, err },
			func(v any) bool { return v.(GreeksData).Extra["delta"] == 0.5 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withExtra := tc.data[:len(tc.data)-1] + `,"futureField":{"value":1}}`
			decoded, err := tc.decode([]byte(withExtra))
			if err != nil {
				t.Fatal(err)
			}
			if !tc.check(decoded) {
				t.Fatalf("decoded = %+v", decoded)
			}
			encoded, _ := json.Marshal(decoded)
			if !reflect.DeepEqual(mustJSON(t, string(encoded)), mustJSON(t, withExtra)) {
				t.Fatalf("round trip %s, want %s", encoded, withExtra)
			}
			empty, _ := tc.decode([]byte(`{}`))
			if encoded, _ := json.Marshal(empty); string(encoded) != `{}` {
				t.Fatalf("empty round trip = %s", encoded)
			}
		})
	}
}

func TestExtraNeverOverridesDeclaredFields(t *testing.T) {
	encoded, _ := json.Marshal(QuoteData{BidPrice: new(1.5), Extra: Extra{"bidPrice": 9.9, "x": 1}})
	if !reflect.DeepEqual(mustJSON(t, string(encoded)), mustJSON(t, `{"bidPrice":1.5,"x":1}`)) {
		t.Fatalf("encoded = %s", encoded)
	}
}

func TestPnlSubscriptionValidation(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	valid := PnlSubscription{AccountID: "a", StartTime: start}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	params := valid.params()
	if params["interval"] != "1m" || params["startTime"] != "2026-01-01T00:00:00Z" {
		t.Fatalf("params = %v", params)
	}
	offset := PnlSubscription{AccountID: "a", StartTime: time.Date(2026, 1, 1, 9, 30, 0, 0, time.FixedZone("ET", -5*3600)), Interval: PnlInterval1mo}
	if offset.params()["startTime"] != "2026-01-01T09:30:00-05:00" {
		t.Fatalf("offset params = %v", offset.params())
	}
	for name, sub := range map[string]PnlSubscription{
		"missing account":  {StartTime: start},
		"missing start":    {AccountID: "a"},
		"unknown interval": {AccountID: "a", StartTime: start, Interval: "2m"},
	} {
		if err := sub.Validate(); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
