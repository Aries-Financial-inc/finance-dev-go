// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func ms(t *testing.T, iso string) int64 {
	t.Helper()
	ts, err := time.Parse(time.RFC3339Nano, iso)
	if err != nil {
		t.Fatal(err)
	}
	return ts.UnixMilli()
}

// Every event captured from staging must decode. Before coerceWire, all but
// the timeAndSales snapshot failed with "cannot decode event data".
func TestStagingMarketEventsDecode(t *testing.T) {
	lines := bytes.Split(bytes.TrimSpace(readFixture(t, "market_staging.json")), []byte("\n"))
	if len(lines) != 6 {
		t.Fatalf("%d fixture lines, want 6", len(lines))
	}
	for i, line := range lines {
		messages, err := decodeFrame(line)
		if err != nil || len(messages) != 1 {
			t.Fatalf("line %d: %v (%d messages)", i, err, len(messages))
		}
		var ev MarketEvent
		if err := messages[0].DecodePayload(&ev); err != nil {
			t.Fatalf("line %d: %v", i, err)
		}
		var derr error
		switch ev.Type {
		case MarketEventQuote:
			_, derr = ev.Quote()
		case MarketEventTrade:
			_, derr = ev.Trade()
		case MarketEventTimeAndSales:
			_, derr = ev.TimeAndSales()
		default:
			t.Fatalf("line %d: unexpected type %q", i, ev.Type)
		}
		if derr != nil {
			t.Errorf("line %d (%s %s): %v", i, ev.Type, ev.Action, derr)
		}
	}
}

func TestStagingMarketEventValues(t *testing.T) {
	lines := bytes.Split(bytes.TrimSpace(readFixture(t, "market_staging.json")), []byte("\n"))
	event := func(i int) MarketEvent {
		messages, _ := decodeFrame(lines[i])
		var ev MarketEvent
		if err := messages[0].DecodePayload(&ev); err != nil {
			t.Fatal(err)
		}
		return ev
	}

	q, err := event(0).Quote() // quote snapshot: ISO timestamp -> Unix ms
	if err != nil || *q.QuoteTimestamp != ms(t, "2026-12-15T10:07:11.371000-05:00") || *q.BidPrice != 330.58 {
		t.Fatalf("quote snapshot = %+v, %v", q, err)
	}
	q, err = event(4).Quote() // quote update: partial, still converts
	if err != nil || *q.QuoteTimestamp != ms(t, "2026-12-15T10:07:11.754000-05:00") || q.BidPrice != nil {
		t.Fatalf("quote update = %+v, %v", q, err)
	}

	tr, err := event(1).Trade() // trade snapshot: numeric tick, ISO timestamp
	if err != nil || *tr.Tick != "25" || *tr.TradeTimestamp != ms(t, "2026-12-15T10:07:11.506000-05:00") ||
		*tr.LastPrice != 330.605 || *tr.TradeSeq != 11938869 {
		t.Fatalf("trade snapshot = %+v, %v", tr, err)
	}
	tr, err = event(2).Trade()
	if err != nil || *tr.Tick != "25" || *tr.Price != 330.59 || *tr.TotalVolume != 5447812 {
		t.Fatalf("trade update = %+v, %v", tr, err)
	}

	ts, err := event(3).TimeAndSales() // timeAndSales update: numbers kept as exact text
	if err != nil || *ts.Price != "330.59" || *ts.Size != "20" || *ts.Tick != "25" || *ts.TradeSeq != "11939011" ||
		*ts.TradeExchange != "NQEX" || *ts.TradeTimestamp != "2026-12-15T10:07:11.621000-05:00" {
		t.Fatalf("time and sales update = %+v, %v", ts, err)
	}

	ts, err = event(5).TimeAndSales() // snapshot: records stay in Extra, untouched
	if err != nil || ts.Extra["records"] == nil {
		t.Fatalf("time and sales snapshot = %+v, %v", ts, err)
	}
}

func TestCoerceWire(t *testing.T) {
	type model struct {
		Price *string  `json:"price,omitempty"`
		Seq   *string  `json:"seq,omitempty"`
		When  *int64   `json:"when,omitempty"`
		Last  *float64 `json:"last,omitempty"`
		Flag  *bool    `json:"flag,omitempty"`
	}
	typ := reflect.TypeOf(model{})
	cases := []struct {
		name, in, want string
	}{
		{"number to string keeps exact text", `{"price":122.7699999999999960209606797434389591217041015625}`, `{"price":"122.7699999999999960209606797434389591217041015625"}`},
		{"integer to string", `{"seq":11451555}`, `{"seq":"11451555"}`},
		{"negative number to string", `{"price":-0.5}`, `{"price":"-0.5"}`},
		{"RFC 3339 with offset to Unix ms", `{"when":"2026-12-15T10:04:26.868000-05:00"}`, `{"when":1797347066868}`},
		{"RFC 3339 UTC", `{"when":"1970-01-01T00:00:01Z"}`, `{"when":1000}`},
		{"digit string to int", `{"when":"1701450000000"}`, `{"when":1701450000000}`},
		{"unparseable string left alone", `{"when":"yesterday"}`, `{"when":"yesterday"}`},
		{"already correct types untouched", `{"price":"1.5","when":1701450000000,"last":1.5,"flag":true}`, `{"price":"1.5","when":1701450000000,"last":1.5,"flag":true}`},
		{"null untouched", `{"price":null,"when":null}`, `{"price":null,"when":null}`},
		{"floats are never coerced", `{"last":"1.5"}`, `{"last":"1.5"}`},
		{"bool not stringified", `{"price":true}`, `{"price":true}`},
		{"unknown fields kept", `{"price":1,"future":{"a":1}}`, `{"future":{"a":1},"price":"1"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := coerceWire([]byte(tc.in), typ)
			if !reflect.DeepEqual(mustJSON(t, string(got)), mustJSON(t, tc.want)) {
				t.Fatalf("coerceWire(%s) = %s, want %s", tc.in, got, tc.want)
			}
		})
	}

	t.Run("unchanged input is returned as is", func(t *testing.T) {
		in := []byte(`{"price":"1.5","when":3}`)
		if got := coerceWire(in, typ); &got[0] != &in[0] {
			t.Fatal("re-encoded input that needed no change")
		}
	})
	for _, in := range []string{`null`, `[1,2]`, `"x"`, `{`, ``} {
		if got := coerceWire([]byte(in), typ); string(got) != in {
			t.Errorf("coerceWire(%q) = %q, want input back", in, got)
		}
	}
}

// A value that is wrong in a way coerceWire does not understand must still
// fail loudly, not decode to a zero value.
func TestMarketDataStillRejectsGarbage(t *testing.T) {
	var q QuoteData
	if err := json.Unmarshal([]byte(`{"quoteTimestamp":"yesterday"}`), &q); err == nil {
		t.Fatal("garbage timestamp decoded")
	}
	var tr TradeData
	if err := json.Unmarshal([]byte(`{"tick":{"a":1}}`), &tr); err == nil {
		t.Fatal("object tick decoded")
	}
	var ts TimeAndSalesData
	if err := json.Unmarshal([]byte(`{"price":[1]}`), &ts); err == nil {
		t.Fatal("array price decoded")
	}
}

// Coercion must not drop undeclared fields.
func TestCoercedEventsKeepExtra(t *testing.T) {
	var ts TimeAndSalesData
	if err := json.Unmarshal([]byte(`{"price":1.25,"future":{"v":1}}`), &ts); err != nil {
		t.Fatal(err)
	}
	if *ts.Price != "1.25" || ts.Extra["future"] == nil {
		t.Fatalf("ts = %+v", ts)
	}
}
