// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

// Package websocket streams market data, TradingView-shaped chart updates
// and account events from the Aries WebSocket API.
//
// The FinanceDev client exposes it as FinanceDev.WebSocket(), with one resource
// per endpoint: Market, Chart and Account. Connect opens a socket,
// authenticates it and returns once the stream is READY:
//
//	sdk := financedev.New()
//	stream, err := sdk.WebSocket().Market.Connect(ctx, websocket.WithAccessToken(accessToken))
//	if err != nil {
//		return err
//	}
//	defer stream.Close()
//
//	_, err = stream.Subscribe(ctx, websocket.MarketSubscription{
//		Symbol:      "AAPL",
//		QuoteFields: websocket.FieldSet{"bidPrice", "askPrice"},
//	})
//	if err != nil {
//		return err
//	}
//	for message, err := range stream.All(ctx) {
//		if err != nil {
//			return err
//		}
//		var event websocket.MarketEvent
//		if err := message.DecodePayload(&event); err != nil {
//			return err
//		}
//		fmt.Println(event.Action, event.Type, event.Symbol)
//	}
//
// # Authentication
//
// Pass an OAuth2 access token with WithAccessToken (recommended with
// Authorization Code or PKCE), a TokenProvider with WithTokenProvider, or
// neither: then the SDK's client ID and client secret are exchanged for a
// client-credentials token, which suits personal clients. Tokens are sent
// only in the protocol's auth message, and error messages are redacted.
//
// # Events and backpressure
//
// One reader goroutine per connection decodes every newline-delimited JSON
// message of each frame, in order. Responses to requests and account
// subscriptions are returned to the caller; every other message is queued
// for Next or All. Drain the queue promptly: when IncomingQueueSize events
// are waiting, the stream fails with ErrBackpressure.
//
// # Reconnects
//
// Transient disconnects are retried with exponential backoff and jitter. The
// new session authenticates again, calling the TokenProvider for a fresh
// token, then replays the active subscriptions. A refreshAuth message from
// the server also calls the TokenProvider. Authentication failures, protocol
// errors and backpressure are terminal: Next returns the error once the
// queued events are drained.
//
// # Errors
//
// Every error matches ErrWebSocket with errors.Is, and also one category:
// ErrConfiguration, ErrConnection (with ErrConnectionState and
// ErrReconnectExhausted), ErrAuthentication, ErrRequest (a *RequestError),
// ErrProtocol, ErrBackpressure or ErrInvalidArgument.
package websocket
