# Aries WebSockets

The SDK includes WebSocket clients for streaming market data,
TradingView-shaped chart updates, and account events. They live in the
[`websocket`](../../websocket) package and are exposed on the client as
`FinanceDev.WebSocket()`, with one resource per endpoint:

| Resource | Endpoint | Stream type |
| --- | --- | --- |
| `sdk.WebSocket().Market` | `wss://api.aries.com/v1/market/ws` | `*websocket.MarketStream` |
| `sdk.WebSocket().Chart` | `wss://api.aries.com/v1/charts/ws` | `*websocket.ChartStream` |
| `sdk.WebSocket().Account` | `wss://api.aries.com/v1/accounts/ws` | `*websocket.AccountStream` |

## Authentication

Pass an OAuth access token (recommended when using Authorization Code or
PKCE), a token provider, or configure `ClientID` and `ClientSecret` on
`FinanceDev`. In the last case the SDK requests a client-credentials token for
personal clients, from the security's `TokenURL`. Partner/business clients
should pass a token obtained through Authorization Code or PKCE. Tokens are
sent only in the protocol auth message and are redacted from error messages.

```go
package main

import (
	"context"
	"fmt"
	"log"

	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/websocket"
)

func main() {
	ctx := context.Background()
	sdk := financedev.New()

	stream, err := sdk.WebSocket().Market.Connect(ctx, websocket.WithAccessToken(accessToken))
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	_, err = stream.Subscribe(ctx, websocket.MarketSubscription{
		Symbol:      "AAPL",
		QuoteFields: websocket.FieldSet{"bidPrice", "askPrice"},
	})
	if err != nil {
		log.Fatal(err)
	}

	for message, err := range stream.All(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(message.Type, string(message.Payload))
	}
}
```

`Connect` returns once the socket is authenticated and `READY`; its context
bounds connecting and authenticating only. The stream then lives until
`Close`. Read events with `All` (a range-over-func iterator) or with `Next`,
which blocks until an event arrives, the context ends, or the stream stops.

To authenticate with SDK credentials instead of a token:

```go
sdk := financedev.New(financedev.WithSecurity(components.Security{
	ClientID:     financedev.String(os.Getenv("FINANCEDEV_CLIENT_ID")),
	ClientSecret: financedev.String(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
}))
stream, err := sdk.WebSocket().Market.Connect(ctx)
```

Streams opened from the same client share one cached client-credentials token,
refreshed 30 seconds before it expires.

## Endpoint examples

Market subscription requests are always sent as an array, including for a
single symbol: `Subscribe` takes one or more `MarketSubscription` values.
Events distinguish the initial `snapshot` from incremental `update` payloads;
updates may contain only changed fields. WebSocket frames can contain multiple
newline-delimited JSON messages, all of which are decoded in order.

Use `websocket.AllFields` for `QuoteFields` or `TradeFields` to request all
fields of a stream; it is sent as `"*"`. The string `"all"` is not a supported
wildcard and produces a server error event. Explicit field lists, such as
`websocket.FieldSet{"bidPrice", "askPrice"}`, are also supported. A
subscription containing only `Symbol` selects both quotes and trades.

Setting `TimeAndSales: true` alone selects only Time & Sales; it does not
implicitly enable quotes or trades. To receive all three streams, subscribe
with:

```go
websocket.MarketSubscription{
	Symbol:       "AAPL",
	QuoteFields:  websocket.AllFields,
	TradeFields:  websocket.AllFields,
	TimeAndSales: true,
}
```

This also applies when selecting Level 2 alone. Request quote/trade fields
explicitly when combining them with Level 2 or Time & Sales.

Unsubscribe from a whole symbol with `stream.UnsubscribeSymbols(ctx, "AAPL")`,
or from part of it with `MarketUnsubscribe`, for example
`MarketUnsubscribe{Symbol: "AAPL", Quote: true}` to stop quotes only or
`MarketUnsubscribe{Symbol: "AAPL", QuoteFields: []string{"askPrice"}}` to drop
a single field. Option expiry dates and contract symbols are available as
correlated requests: `stream.GetOptionExpiryDates(ctx, "AAPL")` and
`stream.GetOptionContractSymbols(ctx, "AAPL", "2026-01-16")`.

### Market event data

Market event payloads decode into `websocket.MarketEvent`, with `Action`
(`snapshot` or `update`), `Type` (`quote`, `trade`, `level2`, or
`timeAndSales`), `Symbol`, and the undecoded `Data`. Decode `Data` with the
helper matching the event type:

```go
var event websocket.MarketEvent
if err := message.DecodePayload(&event); err != nil {
	return err
}
if event.Type == websocket.MarketEventQuote {
	quote, err := event.Quote()
	if err != nil {
		return err
	}
	if quote.BidPrice != nil && quote.AskPrice != nil {
		fmt.Println(*quote.BidPrice, *quote.AskPrice)
	}
}
```

| Event type | Helper | Data fields (wire names) | Go types |
| --- | --- | --- | --- |
| `quote` | `Quote()` | `bidPrice`, `bidChange`, `askPrice`, `askChange`, `midPrice`, `spread` | `*float64` |
| `quote` | `Quote()` | `bidSize`, `bidSizeChange`, `askSize`, `askSizeChange`, `bidTimestamp`, `askTimestamp`, `quoteTimestamp` | `*int64` |
| `quote` | `Quote()` | `bidExchange`, `askExchange` | `*string` |
| `trade` | `Trade()` | `price`, `openPrice`, `highPrice`, `lowPrice`, `lastPrice`, `netChange`, `closePrice`, `previousClosePrice` | `*float64` |
| `trade` | `Trade()` | `size`, `totalVolume`, `tickVolume`, `tradeSeq`, `tradeTimestamp` | `*int64` |
| `trade` | `Trade()` | `tick` | `*string` |
| `timeAndSales` | `TimeAndSales()` | `symbol`, `price`, `size`, `tick`, `tradeSeq`, `tradeExchange`, `tradeTimestamp` | `*string` |
| `level2` | `Level2()` | `orderBook`, `quotes` (split rows with `websocket.ParseLevel2Row`) | `any` |

Timestamps are Unix milliseconds, represented as strings in Time & Sales. Go
fields use descriptive names, such as `TradeTimestamp`. All helper fields are
pointers because field selection and incremental updates can omit values.
Unknown fields are preserved in each model's `Extra` map and written back when
the model is encoded. Merge updates into your previous snapshot if you need a
complete current quote or trade record.

### Chart and account streams

```go
stream, err := sdk.WebSocket().Chart.Connect(ctx, websocket.WithAccessToken(accessToken))
if err != nil {
	return err
}
defer stream.Close()

// Type defaults to websocket.ChartQuotes. Bars (websocket.ChartBars)
// currently arrive in the server's quotes-shaped form.
if _, err := stream.Subscribe(ctx, websocket.ChartSubscription{Symbol: "AAPL"}); err != nil {
	return err
}
for message, err := range stream.All(ctx) {
	if err != nil {
		return err
	}
	var event websocket.ChartEvent
	if err := message.DecodePayload(&event); err != nil {
		return err
	}
	data, err := event.ChartData() // TradingView short names, descriptive Go fields
	if err == nil && data.Quote != nil && data.Quote.Values != nil && data.Quote.Values.LastPrice != nil {
		fmt.Println(event.Symbol, *data.Quote.Values.LastPrice)
	}
}
```

```go
stream, err := sdk.WebSocket().Account.Connect(ctx, websocket.WithAccessToken(accessToken))
if err != nil {
	return err
}
defer stream.Close()

ack, err := stream.SubscribeAccount(ctx, "ACC123")
if err != nil {
	return err
}
var subscribed websocket.SubscribedPayload
if err := ack.DecodePayload(&subscribed); err != nil {
	return err
}
snapshot, err := subscribed.AccountSnapshot()
if err != nil {
	return err
}
fmt.Println(snapshot.Account, len(snapshot.Positions))

for message, err := range stream.All(ctx) {
	if err != nil {
		return err
	}
	fmt.Println(string(message.Payload))
}
```

Account-stream subscribe and unsubscribe methods wait for the server's
correlated acknowledgement and return it; a rejection is returned as a
`*websocket.RequestError`. The account subscription acknowledgement includes
its initial snapshot. Account events decode into `AccountEvent`;
`account.balance.apex` is a partial balance update. P&L events decode into
`PnlEvent`, and watchlist and news events into `TopicEvent`, whose data is an
array. `SubscribePnl` validates locally that the account ID and start time are
set and that the interval is supported (`15s`, `1m`, `5m`, `15m`, `1h`, `1d`,
and `1mo`; empty means `1m`). The start time is sent as an RFC 3339 timestamp
with its zone offset.

## Reconnects, refresh, and cleanup

Transient disconnects (a dropped socket, a missed pong, or a server-side
`authExpired`) use exponential backoff with jitter, authenticate again, then
replay active subscriptions, reflecting any unsubscribes. A static token
cannot be refreshed; supply a `TokenProviderFunc` when tokens need renewal. A
`refreshAuth` message also causes the provider to be called for a fresh token.

```go
provider := websocket.TokenProviderFunc(func(ctx context.Context) (string, error) {
	return refreshAccessToken(ctx)
})
stream, err := sdk.WebSocket().Market.Connect(ctx, websocket.WithTokenProvider(provider))
```

Tune timeouts, keepalive, reconnect backoff, and buffering with
`websocket.Config`. Start from `DefaultConfig` and change the fields you need:

```go
cfg := websocket.DefaultConfig()
cfg.IncomingQueueSize = 10_000
cfg.ReconnectMaxAttempts = 20
stream, err := sdk.WebSocket().Market.Connect(ctx,
	websocket.WithAccessToken(accessToken),
	websocket.WithConfig(cfg),
)
```

| Field | Default | Meaning |
| --- | --- | --- |
| `ConnectTimeout` | 10s | Bounds the WebSocket handshake. |
| `AuthTimeout` | 4s | Bounds the wait for the auth answer. |
| `RequestTimeout` | 10s | Bounds requests and account (un)subscriptions. |
| `PingInterval` / `PongTimeout` | 30s / 10s | Keepalive; a missed pong triggers a reconnect. |
| `CloseTimeout` | 10s | Bounds the close handshake and goroutine shutdown. |
| `Reconnect` / `ReplaySubscriptions` | true / true | Automatic recovery. |
| `ReconnectInitialDelay` / `ReconnectMaxDelay` | 1s / 60s | Exponential backoff bounds. |
| `ReconnectJitter` | 0.2 | ±20% randomisation of each delay. |
| `ReconnectMaxAttempts` | 8 | Attempts before `ErrReconnectExhausted`. |
| `IncomingQueueSize` | 1000 | Events buffered before `ErrBackpressure`. |
| `MaxMessageSize` | 1 MiB | Largest accepted frame. |

`Close` closes the socket and stops the reader and keepalive goroutines; call
it when you are done, typically with `defer`. Events must be drained promptly,
especially for market data: a full queue closes the stream, and `Next` returns
`ErrBackpressure` after the events already queued. `stream.State()` reports the
connection state, `stream.Done()` is closed when the stream stops for good, and
`stream.Err()` returns its terminal error.

Every error matches `websocket.ErrWebSocket` with `errors.Is`, and one
category. Handle `ErrAuthentication`, `ErrRequest` (use `errors.As` with
`*websocket.RequestError` for the status, code, and request ID),
`ErrProtocol`, and `ErrConnection` (including `ErrConnectionState` and
`ErrReconnectExhausted`) separately where the application needs different
recovery behavior.
