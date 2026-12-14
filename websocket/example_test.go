// Hand-maintained WebSocket examples; preserved by Speakeasy persistent edits.

package websocket_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/websocket"
)

func Example_market() {
	ctx := context.Background()
	sdk := financedev.New()

	stream, err := sdk.WebSocket().Market.Connect(ctx, websocket.WithAccessToken("<access token>"))
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	// Quotes, trades and Time & Sales together: Time & Sales alone selects
	// only that stream.
	_, err = stream.Subscribe(ctx, websocket.MarketSubscription{
		Symbol:       "AAPL",
		QuoteFields:  websocket.AllFields,
		TradeFields:  websocket.AllFields,
		TimeAndSales: true,
	})
	if err != nil {
		log.Fatal(err)
	}

	for message, err := range stream.All(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		var event websocket.MarketEvent
		if message.DecodePayload(&event) != nil {
			continue
		}
		if event.Type == websocket.MarketEventQuote {
			quote, err := event.Quote()
			if err == nil && quote.BidPrice != nil {
				fmt.Println(event.Symbol, event.Action, *quote.BidPrice)
			}
		}
	}
}

func Example_chart() {
	ctx := context.Background()
	stream, err := financedev.New().WebSocket().Chart.Connect(ctx, websocket.WithAccessToken("<access token>"))
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	if _, err := stream.Subscribe(ctx, websocket.ChartSubscription{Symbol: "AAPL"}); err != nil {
		log.Fatal(err)
	}
	message, err := stream.Next(ctx)
	if err != nil {
		log.Fatal(err)
	}
	var event websocket.ChartEvent
	if err := message.DecodePayload(&event); err != nil {
		log.Fatal(err)
	}
	data, err := event.ChartData()
	if err == nil && data.Quote != nil && data.Quote.Values != nil && data.Quote.Values.LastPrice != nil {
		fmt.Println(event.Symbol, *data.Quote.Values.LastPrice)
	}
}

func Example_account() {
	ctx := context.Background()
	stream, err := financedev.New().WebSocket().Account.Connect(ctx, websocket.WithAccessToken("<access token>"))
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	// The acknowledgement carries the initial account snapshot.
	ack, err := stream.SubscribeAccount(ctx, "ACC123")
	if err != nil {
		log.Fatal(err)
	}
	var subscribed websocket.SubscribedPayload
	if err := ack.DecodePayload(&subscribed); err != nil {
		log.Fatal(err)
	}
	snapshot, err := subscribed.AccountSnapshot()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(snapshot.Positions), "positions")

	_, err = stream.SubscribePnl(ctx, websocket.PnlSubscription{
		AccountID: "ACC123",
		StartTime: time.Now().Add(-24 * time.Hour),
		Interval:  websocket.PnlInterval5m,
	})
	if err != nil {
		log.Fatal(err)
	}
}

func Example_tokenProvider() {
	ctx := context.Background()

	// refreshAccessToken stands in for your Authorization Code or PKCE
	// refresh logic. It is called on connect, after every reconnect and on
	// refreshAuth.
	refreshAccessToken := func(ctx context.Context) (string, error) { return "<fresh token>", nil }

	cfg := websocket.DefaultConfig()
	cfg.IncomingQueueSize = 10_000

	stream, err := financedev.New().WebSocket().Market.Connect(ctx,
		websocket.WithTokenProvider(websocket.TokenProviderFunc(refreshAccessToken)),
		websocket.WithConfig(cfg),
	)
	switch {
	case errors.Is(err, websocket.ErrAuthentication):
		log.Fatal("check credentials: ", err)
	case err != nil:
		log.Fatal(err)
	}
	defer stream.Close()
}
