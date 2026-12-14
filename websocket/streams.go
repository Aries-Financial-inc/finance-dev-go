// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"context"
	"net/http"
	"net/url"
)

// MarketResource opens market data streams.
type MarketResource struct{ resource }

// Connect opens and authenticates a market data stream. Close it when done.
func (r *MarketResource) Connect(ctx context.Context, opts ...ConnectOption) (*MarketStream, error) {
	conn, err := r.connect(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &MarketStream{conn}, nil
}

// MarketStream is an authenticated market data connection. Read events with
// Next or All; their payloads decode into MarketEvent.
type MarketStream struct{ *Conn }

// Subscribe subscribes to one or more symbols in a single message and returns
// its ID. It does not wait for an acknowledgement: the first event for each
// stream is a "snapshot", followed by "update" events.
func (s *MarketStream) Subscribe(ctx context.Context, items ...MarketSubscription) (string, error) {
	if len(items) == 0 {
		return "", invalidArgument("Subscribe requires at least one MarketSubscription")
	}
	for _, item := range items {
		if item.Symbol == "" {
			return "", invalidArgument("MarketSubscription requires a symbol")
		}
	}
	return s.Conn.Subscribe(ctx, items)
}

// Unsubscribe removes all or part of one or more symbols' subscriptions and
// returns the message ID.
func (s *MarketStream) Unsubscribe(ctx context.Context, items ...MarketUnsubscribe) (string, error) {
	if len(items) == 0 {
		return "", invalidArgument("Unsubscribe requires at least one MarketUnsubscribe")
	}
	return s.Conn.Unsubscribe(ctx, items)
}

// UnsubscribeSymbols removes the whole subscription of each symbol and
// returns the message ID.
func (s *MarketStream) UnsubscribeSymbols(ctx context.Context, symbols ...string) (string, error) {
	if len(symbols) == 0 {
		return "", invalidArgument("UnsubscribeSymbols requires at least one symbol")
	}
	return s.Conn.Unsubscribe(ctx, symbols)
}

// GetOptionExpiryDates requests the option expiration dates of symbol.
func (s *MarketStream) GetOptionExpiryDates(ctx context.Context, symbol string) (Message, error) {
	return s.Request(ctx, RequestPayload{
		Method: http.MethodGet,
		Path:   "/options/" + url.PathEscape(symbol) + "/expiry-dates",
	})
}

// GetOptionContractSymbols requests the option contract symbols of symbol
// that expire on expiration.
func (s *MarketStream) GetOptionContractSymbols(ctx context.Context, symbol, expiration string) (Message, error) {
	return s.Request(ctx, RequestPayload{
		Method: http.MethodGet,
		Path:   "/options/" + url.PathEscape(symbol) + "/contracts/" + url.PathEscape(expiration),
	})
}

// ChartResource opens TradingView-shaped chart streams.
type ChartResource struct{ resource }

// Connect opens and authenticates a chart stream. Close it when done.
func (r *ChartResource) Connect(ctx context.Context, opts ...ConnectOption) (*ChartStream, error) {
	conn, err := r.connect(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &ChartStream{conn}, nil
}

// ChartStream is an authenticated chart connection. Read events with Next or
// All; their payloads decode into ChartEvent.
type ChartStream struct{ *Conn }

// Subscribe subscribes to chart updates for one symbol and returns the
// message ID. An empty Type means ChartQuotes.
func (s *ChartStream) Subscribe(ctx context.Context, subscription ChartSubscription) (string, error) {
	if subscription.Symbol == "" {
		return "", invalidArgument("ChartSubscription requires a symbol")
	}
	return s.Conn.Subscribe(ctx, subscription)
}

// Unsubscribe removes every chart subscription of symbol and returns the
// message ID.
func (s *ChartStream) Unsubscribe(ctx context.Context, symbol string) (string, error) {
	if symbol == "" {
		return "", invalidArgument("Unsubscribe requires a symbol")
	}
	return s.Conn.Unsubscribe(ctx, ChartSubscription{Type: ChartQuotes, Symbol: symbol})
}

// AccountResource opens account event streams.
type AccountResource struct{ resource }

// Connect opens and authenticates an account stream. Close it when done.
func (r *AccountResource) Connect(ctx context.Context, opts ...ConnectOption) (*AccountStream, error) {
	conn, err := r.connect(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &AccountStream{conn}, nil
}

// AccountStream is an authenticated account connection. Its subscribe
// methods wait for the server's "subscribed" acknowledgement and return it;
// decode its payload into SubscribedPayload. Read events with Next or All:
// account events decode into AccountEvent, P&L events into PnlEvent, and
// watchlist and news events into TopicEvent.
type AccountStream struct{ *Conn }

// SubscribeAccount subscribes to account updates. The acknowledgement
// carries the initial AccountSnapshot.
func (s *AccountStream) SubscribeAccount(ctx context.Context, accountID string) (Message, error) {
	if accountID == "" {
		return Message{}, invalidArgument("SubscribeAccount requires an account ID")
	}
	return s.subscribeTopic(ctx, TopicAccount, map[string]any{"accountId": accountID})
}

// SubscribePnl subscribes to profit and loss updates. The subscription is
// validated locally before it is sent.
func (s *AccountStream) SubscribePnl(ctx context.Context, subscription PnlSubscription) (Message, error) {
	if err := subscription.Validate(); err != nil {
		return Message{}, err
	}
	return s.subscribeTopic(ctx, TopicPnl, subscription.params())
}

// SubscribeWatchlist subscribes to watchlist changes.
func (s *AccountStream) SubscribeWatchlist(ctx context.Context) (Message, error) {
	return s.subscribeTopic(ctx, TopicWatchlist, nil)
}

// SubscribeNews subscribes to news, optionally filtered by symbols or
// topics.
func (s *AccountStream) SubscribeNews(ctx context.Context, subscription NewsSubscription) (Message, error) {
	return s.subscribeTopic(ctx, TopicNews, subscription.params())
}

// UnsubscribeAccount stops account updates for accountID.
func (s *AccountStream) UnsubscribeAccount(ctx context.Context, accountID string) (Message, error) {
	return s.unsubscribeTopic(ctx, TopicAccount, map[string]any{"accountId": accountID})
}

// UnsubscribePnl stops profit and loss updates for accountID.
func (s *AccountStream) UnsubscribePnl(ctx context.Context, accountID string) (Message, error) {
	return s.unsubscribeTopic(ctx, TopicPnl, map[string]any{"accountId": accountID})
}

// UnsubscribeWatchlist stops watchlist updates.
func (s *AccountStream) UnsubscribeWatchlist(ctx context.Context) (Message, error) {
	return s.unsubscribeTopic(ctx, TopicWatchlist, nil)
}

// UnsubscribeNews stops news updates.
func (s *AccountStream) UnsubscribeNews(ctx context.Context) (Message, error) {
	return s.unsubscribeTopic(ctx, TopicNews, nil)
}

// topicPayload builds {"topic": topic, "params": params}, leaving params out
// when nil.
func topicPayload(topic string, params map[string]any) map[string]any {
	payload := map[string]any{"topic": topic}
	if params != nil {
		payload["params"] = params
	}
	return payload
}

// subscribeTopic waits for the acknowledgement, then records the
// subscription for replay after a reconnect.
func (s *AccountStream) subscribeTopic(ctx context.Context, topic string, params map[string]any) (Message, error) {
	return s.exchange(ctx, TypeSubscribe, topicPayload(topic, params), func(message genericMessage) {
		s.active.put(subscriptionKey(message), message)
	})
}

// unsubscribeTopic waits for the acknowledgement, then removes the matching
// subscriptions from replay.
func (s *AccountStream) unsubscribeTopic(ctx context.Context, topic string, params map[string]any) (Message, error) {
	return s.exchange(ctx, TypeUnsubscribe, topicPayload(topic, params), func(genericMessage) {
		s.active.removeTopic(topic, params)
	})
}
