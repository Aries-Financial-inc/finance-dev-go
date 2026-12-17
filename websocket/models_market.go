// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"encoding/json"
	"reflect"
	"strings"
)

// FieldSet selects market data fields by wire name, such as "bidPrice". Use
// AllFields to request every field.
type FieldSet []string

// AllFields requests every field of a stream. It is sent as "*"; the string
// "all" is not a supported wildcard and produces a server error event.
var AllFields = FieldSet{"*"}

// MarshalJSON writes AllFields as "*" and other sets as an array.
func (f FieldSet) MarshalJSON() ([]byte, error) {
	if len(f) == 1 && f[0] == "*" {
		return []byte(`"*"`), nil
	}
	return json.Marshal([]string(f))
}

// UnmarshalJSON accepts "*" or an array of field names.
func (f *FieldSet) UnmarshalJSON(data []byte) error {
	var single string
	if json.Unmarshal(data, &single) == nil {
		*f = FieldSet{single}
		return nil
	}
	var names []string
	if err := json.Unmarshal(data, &names); err != nil {
		return err
	}
	*f = names
	return nil
}

// MarketSubscription selects the streams to receive for one symbol.
//
// A subscription with only Symbol selects both quotes and trades. Setting
// TimeAndSales or Level2 alone selects only that stream: set QuoteFields and
// TradeFields (for example to AllFields) to combine them with quotes and
// trades.
type MarketSubscription struct {
	Symbol             string   `json:"symbol"`
	SymbolType         string   `json:"symbolType,omitempty"`
	QuoteFields        FieldSet `json:"quoteFields,omitempty"`
	TradeFields        FieldSet `json:"tradeFields,omitempty"`
	Level2             bool     `json:"level2,omitempty"`
	TimeAndSales       bool     `json:"timeAndSales,omitempty"`
	TimeAndSalesFields FieldSet `json:"timeAndSalesFields,omitempty"`
	GreeksFields       FieldSet `json:"greeksFields,omitempty"`
	// Extra holds fields to send that this type does not declare.
	Extra Extra `json:"-"`
}

type marketSubscriptionJSON MarketSubscription

// MarshalJSON includes Extra.
func (s MarketSubscription) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(marketSubscriptionJSON(s), s.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (s *MarketSubscription) UnmarshalJSON(data []byte) error {
	var decoded marketSubscriptionJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*s = MarketSubscription(decoded)
	s.Extra = extra
	return nil
}

// MarketUnsubscribe removes all or part of a symbol's market subscription.
// With only Symbol set, the whole subscription is removed. The boolean flags
// remove a whole stream; the field lists remove individual fields.
type MarketUnsubscribe struct {
	Symbol       string   `json:"symbol"`
	Quote        bool     `json:"quote,omitempty"`
	Trade        bool     `json:"trade,omitempty"`
	Level2       bool     `json:"level2,omitempty"`
	TimeAndSales bool     `json:"timeAndSales,omitempty"`
	Greeks       bool     `json:"greeks,omitempty"`
	QuoteFields  []string `json:"quoteFields,omitempty"`
	TradeFields  []string `json:"tradeFields,omitempty"`
	GreeksFields []string `json:"greeksFields,omitempty"`
	// Extra holds fields to send that this type does not declare.
	Extra Extra `json:"-"`
}

type marketUnsubscribeJSON MarketUnsubscribe

// MarshalJSON includes Extra.
func (u MarketUnsubscribe) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(marketUnsubscribeJSON(u), u.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (u *MarketUnsubscribe) UnmarshalJSON(data []byte) error {
	var decoded marketUnsubscribeJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*u = MarketUnsubscribe(decoded)
	u.Extra = extra
	return nil
}

// Market event types and actions.
const (
	MarketEventQuote        = "quote"
	MarketEventTrade        = "trade"
	MarketEventLevel2       = "level2"
	MarketEventTimeAndSales = "timeAndSales"
	MarketEventGreeks       = "greeks"

	// ActionSnapshot marks the first, complete event for a subscription.
	ActionSnapshot = "snapshot"
	// ActionUpdate marks an incremental event, which may carry only the
	// fields that changed.
	ActionUpdate = "update"
)

// MarketEvent is the payload of a market "event" message. Decode Data with
// the helper matching Type, such as Quote for "quote" events.
type MarketEvent struct {
	Type   string          `json:"type,omitempty"`
	Action string          `json:"action,omitempty"`
	Symbol string          `json:"symbol,omitempty"`
	ID     string          `json:"id,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
	Extra  Extra           `json:"-"`
}

type marketEventJSON MarketEvent

// MarshalJSON includes Extra.
func (e MarketEvent) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(marketEventJSON(e), e.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (e *MarketEvent) UnmarshalJSON(data []byte) error {
	var decoded marketEventJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*e = MarketEvent(decoded)
	e.Extra = extra
	return nil
}

func decodeData[T any](data json.RawMessage) (*T, error) {
	value := new(T)
	if len(data) == 0 || isJSONNull(data) {
		return value, nil
	}
	if err := json.Unmarshal(data, value); err != nil {
		return nil, protocolError("cannot decode event data", err)
	}
	return value, nil
}

// Quote decodes Data of a "quote" event.
func (e MarketEvent) Quote() (*QuoteData, error) { return decodeData[QuoteData](e.Data) }

// Trade decodes Data of a "trade" event.
func (e MarketEvent) Trade() (*TradeData, error) { return decodeData[TradeData](e.Data) }

// Level2 decodes Data of a "level2" event.
func (e MarketEvent) Level2() (*Level2Data, error) { return decodeData[Level2Data](e.Data) }

// TimeAndSales decodes Data of a "timeAndSales" event.
func (e MarketEvent) TimeAndSales() (*TimeAndSalesData, error) {
	return decodeData[TimeAndSalesData](e.Data)
}

// Greeks decodes Data of a "greeks" event.
func (e MarketEvent) Greeks() (*GreeksData, error) { return decodeData[GreeksData](e.Data) }

// QuoteData is bid and ask data. Every field is optional because field
// selection and incremental updates omit values: merge updates into the
// previous snapshot for a complete quote. Timestamps are Unix milliseconds;
// the server sends them as ISO-8601 strings and decoding converts them.
type QuoteData struct {
	BidPrice       *float64 `json:"bidPrice,omitempty"`
	BidChange      *float64 `json:"bidChange,omitempty"`
	BidSize        *int64   `json:"bidSize,omitempty"`
	BidSizeChange  *int64   `json:"bidSizeChange,omitempty"`
	BidTimestamp   *int64   `json:"bidTimestamp,omitempty"`
	BidExchange    *string  `json:"bidExchange,omitempty"`
	AskPrice       *float64 `json:"askPrice,omitempty"`
	AskChange      *float64 `json:"askChange,omitempty"`
	AskSize        *int64   `json:"askSize,omitempty"`
	AskSizeChange  *int64   `json:"askSizeChange,omitempty"`
	AskTimestamp   *int64   `json:"askTimestamp,omitempty"`
	AskExchange    *string  `json:"askExchange,omitempty"`
	QuoteTimestamp *int64   `json:"quoteTimestamp,omitempty"`
	MidPrice       *float64 `json:"midPrice,omitempty"`
	Spread         *float64 `json:"spread,omitempty"`
	Extra          Extra    `json:"-"`
}

type quoteDataJSON QuoteData

// MarshalJSON includes Extra.
func (q QuoteData) MarshalJSON() ([]byte, error) { return encodeWithExtra(quoteDataJSON(q), q.Extra) }

// UnmarshalJSON keeps undeclared fields in Extra.
func (q *QuoteData) UnmarshalJSON(data []byte) error {
	var decoded quoteDataJSON
	extra, err := decodeWithExtra(coerceWire(data, reflect.TypeOf(decoded)), &decoded)
	if err != nil {
		return err
	}
	*q = QuoteData(decoded)
	q.Extra = extra
	return nil
}

// TradeData is last sale, volume and OHLC data. Every field is optional
// because incremental updates omit values. Timestamps are Unix milliseconds;
// the server sends them as ISO-8601 strings and decoding converts them. Tick
// is a string; the server sends a number and decoding converts it.
type TradeData struct {
	Price              *float64 `json:"price,omitempty"`
	Size               *int64   `json:"size,omitempty"`
	TotalVolume        *int64   `json:"totalVolume,omitempty"`
	TickVolume         *int64   `json:"tickVolume,omitempty"`
	OpenPrice          *float64 `json:"openPrice,omitempty"`
	HighPrice          *float64 `json:"highPrice,omitempty"`
	LowPrice           *float64 `json:"lowPrice,omitempty"`
	LastPrice          *float64 `json:"lastPrice,omitempty"`
	NetChange          *float64 `json:"netChange,omitempty"`
	Tick               *string  `json:"tick,omitempty"`
	TradeSeq           *int64   `json:"tradeSeq,omitempty"`
	TradeTimestamp     *int64   `json:"tradeTimestamp,omitempty"`
	ClosePrice         *float64 `json:"closePrice,omitempty"`
	PreviousClosePrice *float64 `json:"previousClosePrice,omitempty"`
	Extra              Extra    `json:"-"`
}

type tradeDataJSON TradeData

// MarshalJSON includes Extra.
func (t TradeData) MarshalJSON() ([]byte, error) { return encodeWithExtra(tradeDataJSON(t), t.Extra) }

// UnmarshalJSON keeps undeclared fields in Extra.
func (t *TradeData) UnmarshalJSON(data []byte) error {
	var decoded tradeDataJSON
	extra, err := decodeWithExtra(coerceWire(data, reflect.TypeOf(decoded)), &decoded)
	if err != nil {
		return err
	}
	*t = TradeData(decoded)
	t.Extra = extra
	return nil
}

// Level2Data is order book data in the server's compact form. Split
// delimited rows with ParseLevel2Row.
type Level2Data struct {
	OrderBook any   `json:"orderBook,omitempty"`
	Quotes    any   `json:"quotes,omitempty"`
	Extra     Extra `json:"-"`
}

type level2DataJSON Level2Data

// MarshalJSON includes Extra.
func (l Level2Data) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(level2DataJSON(l), l.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (l *Level2Data) UnmarshalJSON(data []byte) error {
	var decoded level2DataJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*l = Level2Data(decoded)
	l.Extra = extra
	return nil
}

// ParseLevel2Row splits a compact order book row without imposing a numeric
// schema. An empty separator means ",".
func ParseLevel2Row(row, separator string) []string {
	if separator == "" {
		separator = ","
	}
	return strings.Split(row, separator)
}

// TimeAndSalesData is a single execution. Prices, sizes and sequence numbers
// are held as strings. Snapshot events send them as strings and update events
// as numbers; decoding accepts both and keeps the exact text (see coerceWire).
// TradeTimestamp is the ISO-8601 string the server sends, not Unix
// milliseconds. Fields are absent when not selected.
type TimeAndSalesData struct {
	Symbol         *string `json:"symbol,omitempty"`
	Price          *string `json:"price,omitempty"`
	Size           *string `json:"size,omitempty"`
	Tick           *string `json:"tick,omitempty"`
	TradeSeq       *string `json:"tradeSeq,omitempty"`
	TradeExchange  *string `json:"tradeExchange,omitempty"`
	TradeTimestamp *string `json:"tradeTimestamp,omitempty"`
	Extra          Extra   `json:"-"`
}

type timeAndSalesDataJSON TimeAndSalesData

// MarshalJSON includes Extra.
func (t TimeAndSalesData) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(timeAndSalesDataJSON(t), t.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (t *TimeAndSalesData) UnmarshalJSON(data []byte) error {
	var decoded timeAndSalesDataJSON
	extra, err := decodeWithExtra(coerceWire(data, reflect.TypeOf(decoded)), &decoded)
	if err != nil {
		return err
	}
	*t = TimeAndSalesData(decoded)
	t.Extra = extra
	return nil
}

// GreeksData holds option greeks. The fields are not yet modelled, so every
// value is in Extra under its wire name.
type GreeksData struct {
	Extra Extra `json:"-"`
}

type greeksDataJSON GreeksData

// MarshalJSON writes the fields held in Extra.
func (g GreeksData) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(greeksDataJSON(g), g.Extra)
}

// UnmarshalJSON keeps every field in Extra.
func (g *GreeksData) UnmarshalJSON(data []byte) error {
	var decoded greeksDataJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	g.Extra = extra
	return nil
}
