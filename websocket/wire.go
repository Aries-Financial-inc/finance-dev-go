// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The market feed does not send the scalar types its documentation and our
// models assume. Checked against live staging on 2026-12-15 (about 10,000
// events per 25s for AAPL, NVDA, SPY, TSLA), all of these failed to decode:
//
//	quote.quoteTimestamp    ISO-8601 string with offset, model is Unix ms int64
//	trade.tradeTimestamp    ISO-8601 string with offset, model is Unix ms int64
//	trade.tick              number, model is string
//	timeAndSales.price,
//	  size, tick, tradeSeq  number in "update" events, string in "snapshot"
//	                        events, model is string
//
// Without this step encoding/json rejects the whole event, so QuoteData,
// TradeData and TimeAndSalesData returned "cannot decode event data" for about
// 99.9% of events and a consumer saw a feed that looked connected but silent.
//
// coerceWire rewrites those values before decoding, using only the declared
// field types, so the public models do not change:
//
//   - a JSON number where the model has a string keeps its exact text
//     (122.41 becomes "122.41"; no float round trip);
//   - an RFC 3339 string, or a string of digits, where the model has an
//     integer becomes a JSON number. RFC 3339 becomes Unix milliseconds,
//     which is what the models document, so the UTC offset is applied;
//   - anything else is left alone, so a genuinely malformed value still
//     fails with the usual decode error.
//
// The server is inconsistent with itself (timeAndSales.price is a string in
// snapshots and a number in updates), so fix it at the source too. See
// .speakeasy/overlays/wire-fixes.yaml, "WEBSOCKET".

type wireKind uint8

const (
	wireString wireKind = iota + 1 // model has *string
	wireInt                        // model has *int64
)

var wirePlanCache sync.Map // reflect.Type -> map[string]wireKind

// wirePlan lists the JSON names of the string and integer fields of struct
// type t. Floats and bools are never coerced.
func wirePlan(t reflect.Type) map[string]wireKind {
	if cached, ok := wirePlanCache.Load(t); ok {
		return cached.(map[string]wireKind)
	}
	plan := map[string]wireKind{}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}
		ft := field.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		switch ft.Kind() {
		case reflect.String:
			plan[name] = wireString
		case reflect.Int64:
			plan[name] = wireInt
		}
	}
	wirePlanCache.Store(t, plan)
	return plan
}

// coerceWire returns data with scalar values rewritten to the types of the
// struct type t (a model without custom JSON methods, such as quoteDataJSON).
// It returns data itself, without re-encoding, when nothing needed to change,
// and also when data is not a JSON object, so the caller reports that error.
func coerceWire(data []byte, t reflect.Type) []byte {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		return data
	}
	changed := false
	for name, kind := range wirePlan(t) {
		raw, ok := fields[name]
		if !ok || len(raw) == 0 {
			continue
		}
		switch kind {
		case wireString:
			if c := raw[0]; c == '-' || (c >= '0' && c <= '9') {
				fields[name] = json.RawMessage(strconv.Quote(string(raw)))
				changed = true
			}
		case wireInt:
			if raw[0] != '"' {
				continue
			}
			var s string
			if json.Unmarshal(raw, &s) != nil {
				continue
			}
			if ts, err := time.Parse(time.RFC3339Nano, s); err == nil {
				fields[name] = json.RawMessage(strconv.FormatInt(ts.UnixMilli(), 10))
				changed = true
			} else if n, err := strconv.ParseInt(s, 10, 64); err == nil {
				fields[name] = json.RawMessage(strconv.FormatInt(n, 10))
				changed = true
			}
		}
	}
	if !changed {
		return data
	}
	out, err := json.Marshal(fields)
	if err != nil {
		return data
	}
	return out
}
