// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import "encoding/json"

// Chart data types.
const (
	ChartQuotes = "quotes"
	// ChartBars requests bars. Bars currently arrive in the server's
	// quotes-shaped form.
	ChartBars = "bars"
)

// ChartSubscription selects TradingView-shaped chart updates for one symbol.
type ChartSubscription struct {
	// Type is the chart data type, ChartQuotes (the default when empty) or
	// ChartBars.
	Type       string `json:"type"`
	Symbol     string `json:"symbol"`
	SymbolType string `json:"symbolType,omitempty"`
	Extra      Extra  `json:"-"`
}

type chartSubscriptionJSON ChartSubscription

// MarshalJSON includes Extra and defaults Type to ChartQuotes.
func (s ChartSubscription) MarshalJSON() ([]byte, error) {
	if s.Type == "" {
		s.Type = ChartQuotes
	}
	return encodeWithExtra(chartSubscriptionJSON(s), s.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (s *ChartSubscription) UnmarshalJSON(data []byte) error {
	var decoded chartSubscriptionJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*s = ChartSubscription(decoded)
	s.Extra = extra
	return nil
}

// ChartEvent is the payload of a chart "event" message. Decode Data with
// ChartData.
type ChartEvent struct {
	Type   string          `json:"type,omitempty"`
	Symbol string          `json:"symbol,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
	Extra  Extra           `json:"-"`
}

type chartEventJSON ChartEvent

// MarshalJSON includes Extra.
func (e ChartEvent) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(chartEventJSON(e), e.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (e *ChartEvent) UnmarshalJSON(data []byte) error {
	var decoded chartEventJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*e = ChartEvent(decoded)
	e.Extra = extra
	return nil
}

// ChartData decodes Data into its quote and trade parts.
func (e ChartEvent) ChartData() (*ChartData, error) { return decodeData[ChartData](e.Data) }

// ChartData is the data of a chart event.
type ChartData struct {
	IsDelayed *bool             `json:"isDelayed,omitempty"`
	Quote     *TradingViewQuote `json:"quote,omitempty"`
	Trade     *TradingViewTrade `json:"trade,omitempty"`
	Extra     Extra             `json:"-"`
}

type chartDataJSON ChartData

// MarshalJSON includes Extra.
func (d ChartData) MarshalJSON() ([]byte, error) { return encodeWithExtra(chartDataJSON(d), d.Extra) }

// UnmarshalJSON keeps undeclared fields in Extra.
func (d *ChartData) UnmarshalJSON(data []byte) error {
	var decoded chartDataJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*d = ChartData(decoded)
	d.Extra = extra
	return nil
}

// TradingViewQuote is a TradingView-compatible quote. The wire uses short
// names (s, n, v); the Go fields are descriptive.
type TradingViewQuote struct {
	Status *string                 `json:"s,omitempty"`
	Name   *string                 `json:"n,omitempty"`
	Values *TradingViewQuoteValues `json:"v,omitempty"`
	Extra  Extra                   `json:"-"`
}

type tradingViewQuoteJSON TradingViewQuote

// MarshalJSON includes Extra.
func (q TradingViewQuote) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(tradingViewQuoteJSON(q), q.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (q *TradingViewQuote) UnmarshalJSON(data []byte) error {
	var decoded tradingViewQuoteJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*q = TradingViewQuote(decoded)
	q.Extra = extra
	return nil
}

// TradingViewQuoteValues holds the values of a TradingViewQuote.
type TradingViewQuoteValues struct {
	Change             *float64 `json:"ch,omitempty"`
	ChangePercent      *float64 `json:"chp,omitempty"`
	LastPrice          *float64 `json:"lp,omitempty"`
	Ask                *float64 `json:"ask,omitempty"`
	Bid                *float64 `json:"bid,omitempty"`
	OpenPrice          *float64 `json:"open_price,omitempty"`
	HighPrice          *float64 `json:"high_price,omitempty"`
	LowPrice           *float64 `json:"low_price,omitempty"`
	PreviousClosePrice *float64 `json:"prev_close_price,omitempty"`
	Volume             *float64 `json:"volume,omitempty"`
	Exchange           *string  `json:"exchange,omitempty"`
	ShortName          *string  `json:"short_name,omitempty"`
	Extra              Extra    `json:"-"`
}

type tradingViewQuoteValuesJSON TradingViewQuoteValues

// MarshalJSON includes Extra.
func (v TradingViewQuoteValues) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(tradingViewQuoteValuesJSON(v), v.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (v *TradingViewQuoteValues) UnmarshalJSON(data []byte) error {
	var decoded tradingViewQuoteValuesJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*v = TradingViewQuoteValues(decoded)
	v.Extra = extra
	return nil
}

// TradingViewTrade is a TradingView-compatible last trade. The wire uses
// short names (s, t, lp, v); the Go fields are descriptive.
type TradingViewTrade struct {
	Status    *string  `json:"s,omitempty"`
	Timestamp *int64   `json:"t,omitempty"`
	LastPrice *float64 `json:"lp,omitempty"`
	Volume    *float64 `json:"v,omitempty"`
	Extra     Extra    `json:"-"`
}

type tradingViewTradeJSON TradingViewTrade

// MarshalJSON includes Extra.
func (t TradingViewTrade) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(tradingViewTradeJSON(t), t.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (t *TradingViewTrade) UnmarshalJSON(data []byte) error {
	var decoded tradingViewTradeJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*t = TradingViewTrade(decoded)
	t.Extra = extra
	return nil
}
