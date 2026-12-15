Sanitized protocol examples copied from the public AsyncAPI documents:

- `market.json`: https://finance.dev/asyncapi-specs/market-data.json
- `chart.json`: https://finance.dev/asyncapi-specs/tradingview-chart.json
- `account.json`: https://finance.dev/asyncapi-specs/account-updates.json

Captured from the live staging market feed (not from the AsyncAPI documents):

- `market_staging.json`: one event per line, AAPL, 2026-12-15, trimmed to the fields that matter.
  Unlike the examples above these carry the types the server really sends: ISO-8601
  `quoteTimestamp` / `tradeTimestamp`, numeric `trade.tick`, and numeric `timeAndSales`
  `price`/`size`/`tick`/`tradeSeq` in updates (strings inside `records` in snapshots).
  See `wire.go` and `.speakeasy/overlays/wire-fixes.yaml`. Used by `wire_test.go`.
