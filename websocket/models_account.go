// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"encoding/json"
	"time"
)

// Account stream topics.
const (
	TopicAccount   = "account"
	TopicPnl       = "pnl"
	TopicWatchlist = "watchlist"
	TopicNews      = "news"
)

// P&L intervals supported by the server.
const (
	PnlInterval15s = "15s"
	PnlInterval1m  = "1m"
	PnlInterval5m  = "5m"
	PnlInterval15m = "15m"
	PnlInterval1h  = "1h"
	PnlInterval1d  = "1d"
	PnlInterval1mo = "1mo"
)

var pnlIntervals = map[string]bool{
	PnlInterval15s: true, PnlInterval1m: true, PnlInterval5m: true, PnlInterval15m: true,
	PnlInterval1h: true, PnlInterval1d: true, PnlInterval1mo: true,
}

// PnlSubscription selects profit and loss updates for one account.
type PnlSubscription struct {
	AccountID string
	// StartTime is the start of the P&L series. It is sent as an RFC 3339
	// timestamp with its zone offset.
	StartTime time.Time
	// Interval is one of the PnlInterval constants. Empty means "1m".
	Interval string
}

// Validate checks the subscription locally, before it is sent. It returns an
// error matching ErrInvalidArgument when the account ID or start time is
// missing, or when the interval is not supported.
func (s PnlSubscription) Validate() error {
	if s.AccountID == "" {
		return invalidArgument("P&L subscription requires an account ID")
	}
	if s.StartTime.IsZero() {
		return invalidArgument("P&L subscription requires a start time")
	}
	if !pnlIntervals[s.interval()] {
		return invalidArgument("unsupported P&L interval %q", s.Interval)
	}
	return nil
}

func (s PnlSubscription) interval() string {
	if s.Interval == "" {
		return PnlInterval1m
	}
	return s.Interval
}

func (s PnlSubscription) params() map[string]any {
	return map[string]any{
		"accountId": s.AccountID,
		"startTime": s.StartTime.Format(time.RFC3339Nano),
		"interval":  s.interval(),
	}
}

// NewsSubscription filters the news topic. Leave both fields empty for all
// news.
type NewsSubscription struct {
	Symbols []string
	Topics  []string
}

func (s NewsSubscription) params() map[string]any {
	params := map[string]any{}
	if s.Symbols != nil {
		params["symbols"] = s.Symbols
	}
	if s.Topics != nil {
		params["topics"] = s.Topics
	}
	return params
}

// SubscribedPayload is the payload of a "subscribed" acknowledgement. For the
// account topic, Data holds the initial AccountSnapshot.
type SubscribedPayload struct {
	Status int             `json:"status,omitempty"`
	Topic  string          `json:"topic,omitempty"`
	Params map[string]any  `json:"params,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
	Extra  Extra           `json:"-"`
}

type subscribedPayloadJSON SubscribedPayload

// MarshalJSON includes Extra.
func (p SubscribedPayload) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(subscribedPayloadJSON(p), p.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (p *SubscribedPayload) UnmarshalJSON(data []byte) error {
	var decoded subscribedPayloadJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*p = SubscribedPayload(decoded)
	p.Extra = extra
	return nil
}

// AccountSnapshot decodes Data of an account subscription acknowledgement.
func (p SubscribedPayload) AccountSnapshot() (*AccountSnapshot, error) {
	return decodeData[AccountSnapshot](p.Data)
}

// AccountSnapshot is the initial account state sent with the account
// subscription acknowledgement.
type AccountSnapshot struct {
	Account   map[string]any   `json:"account"`
	Positions []map[string]any `json:"positions"`
	OrdersV2  []map[string]any `json:"ordersV2"`
	Extra     Extra            `json:"-"`
}

type accountSnapshotJSON AccountSnapshot

// MarshalJSON includes Extra.
func (s AccountSnapshot) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(accountSnapshotJSON(s), s.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (s *AccountSnapshot) UnmarshalJSON(data []byte) error {
	var decoded accountSnapshotJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*s = AccountSnapshot(decoded)
	s.Extra = extra
	return nil
}

// AccountEvent is the payload of an account topic event. Name identifies the
// change; for example "account.balance.apex" is a partial balance update.
type AccountEvent struct {
	Topic  string         `json:"topic"`
	Name   string         `json:"name"`
	Target string         `json:"target,omitempty"`
	Data   map[string]any `json:"data"`
	Extra  Extra          `json:"-"`
}

type accountEventJSON AccountEvent

// MarshalJSON includes Extra.
func (e AccountEvent) MarshalJSON() ([]byte, error) {
	return encodeWithExtra(accountEventJSON(e), e.Extra)
}

// UnmarshalJSON keeps undeclared fields in Extra.
func (e *AccountEvent) UnmarshalJSON(data []byte) error {
	var decoded accountEventJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*e = AccountEvent(decoded)
	e.Extra = extra
	return nil
}

// PnlEvent is the payload of a P&L topic event.
type PnlEvent struct {
	Topic string         `json:"topic"`
	Data  map[string]any `json:"data"`
	Extra Extra          `json:"-"`
}

type pnlEventJSON PnlEvent

// MarshalJSON includes Extra.
func (e PnlEvent) MarshalJSON() ([]byte, error) { return encodeWithExtra(pnlEventJSON(e), e.Extra) }

// UnmarshalJSON keeps undeclared fields in Extra.
func (e *PnlEvent) UnmarshalJSON(data []byte) error {
	var decoded pnlEventJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*e = PnlEvent(decoded)
	e.Extra = extra
	return nil
}

// TopicEvent is the payload of a watchlist or news event, whose data is an
// array.
type TopicEvent struct {
	Topic string           `json:"topic"`
	Data  []map[string]any `json:"data"`
	Extra Extra            `json:"-"`
}

type topicEventJSON TopicEvent

// MarshalJSON includes Extra.
func (e TopicEvent) MarshalJSON() ([]byte, error) { return encodeWithExtra(topicEventJSON(e), e.Extra) }

// UnmarshalJSON keeps undeclared fields in Extra.
func (e *TopicEvent) UnmarshalJSON(data []byte) error {
	var decoded topicEventJSON
	extra, err := decodeWithExtra(data, &decoded)
	if err != nil {
		return err
	}
	*e = TopicEvent(decoded)
	e.Extra = extra
	return nil
}
