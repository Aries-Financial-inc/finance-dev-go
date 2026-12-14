# CorporateActions

## Overview

### Available Operations

* [GetDividends](#getdividends) - Get Dividend History
* [GetIpoCalendar](#getipocalendar) - Get IPO Calendar
* [GetSpinoffs](#getspinoffs) - Get Corporate Spinoffs
* [GetTenderOffers](#gettenderoffers) - Get Tender Offers
* [GetSplits](#getsplits) - Get Stock Split History

## GetDividends

Retrieve historical dividend payments including declaration dates, ex-dividend dates, payment dates, and dividend amounts per share. `ticker` accepts a single symbol only. Use `tickersAnyOf` for multiple symbols. If `ticker` contains multiple comma-separated values, the API returns 400: "Multiple tickers are not supported. Please provide a single ticker." If both `ticker` and `tickersAnyOf` are set, the API returns 400: "Cannot specify both ticker and tickersAnyOf. Use ticker for a single symbol or tickersAnyOf for multiple."

### Example Usage

<!-- UsageSnippet language="go" operationID="getDividends" method="get" path="/v1/corporate-actions/dividends" example="default" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New(
        financedev.WithSecurity(components.Security{
            ClientID: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
            ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
        }),
    )

    res, err := s.CorporateActions.GetDividends(ctx, operations.GetDividendsRequest{
        Ticker: financedev.Pointer("AAPL"),
        TickersAnyOf: financedev.Pointer("AAPL,MSFT,GOOG"),
        TickerFrom: financedev.Pointer("A"),
        TickerAfter: financedev.Pointer("A"),
        TickerTo: financedev.Pointer("Z"),
        TickerBefore: financedev.Pointer("Z"),
        ExDividendDate: types.MustNewDateFromString("2024-08-11"),
        ExDividendDateFrom: types.MustNewDateFromString("2024-01-01"),
        ExDividendDateAfter: types.MustNewDateFromString("2024-01-01"),
        ExDividendDateTo: types.MustNewDateFromString("2024-12-31"),
        ExDividendDateBefore: types.MustNewDateFromString("2024-12-31"),
        Frequency: financedev.Pointer[int64](4),
        FrequencyMin: financedev.Pointer[int64](1),
        FrequencyAbove: financedev.Pointer[int64](0),
        FrequencyMax: financedev.Pointer[int64](12),
        FrequencyBelow: financedev.Pointer[int64](13),
        DistributionType: operations.DistributionTypeRecurring.ToPointer(),
        DistributionTypes: financedev.Pointer("recurring,special"),
        Limit: financedev.Pointer[int64](100),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.DividendsResponse != nil {
        for {
            // handle items

            res, err = res.Next()

            if err != nil {
                // handle error
            }

            if res == nil {
                break
            }
        }
    }
}
```

### Parameters

| Parameter                                                                        | Type                                                                             | Required                                                                         | Description                                                                      |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `ctx`                                                                            | [context.Context](https://pkg.go.dev/context#Context)                            | :heavy_check_mark:                                                               | The context to use for the request.                                              |
| `request`                                                                        | [operations.GetDividendsRequest](../../models/operations/getdividendsrequest.md) | :heavy_check_mark:                                                               | The request object to use for the request.                                       |
| `opts`                                                                           | [][operations.Option](../../models/operations/option.md)                         | :heavy_minus_sign:                                                               | The options for this request.                                                    |

### Response

**[*operations.GetDividendsResponse](../../models/operations/getdividendsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetIpoCalendar

Retrieve upcoming and recent initial public offerings (IPOs) including offering dates, price ranges, share counts, and underwriters.

### Example Usage

<!-- UsageSnippet language="go" operationID="getIpoCalendar" method="get" path="/v1/corporate-actions/ipo-calendar" example="default" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New(
        financedev.WithSecurity(components.Security{
            ClientID: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
            ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
        }),
    )

    res, err := s.CorporateActions.GetIpoCalendar(ctx, types.MustDateFromString("2024-01-01"), types.MustDateFromString("2024-12-31"))
    if err != nil {
        log.Fatal(err)
    }
    if res.IpoCalendarResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              | Example                                                                                  |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |                                                                                          |
| `from`                                                                                   | [types.Date](../../types/date.md)                                                        | :heavy_check_mark:                                                                       | Start date in YYYY-MM-DD format. Enter the first date to include in the research window. | 2024-01-01                                                                               |
| `to`                                                                                     | [types.Date](../../types/date.md)                                                        | :heavy_check_mark:                                                                       | End date in YYYY-MM-DD format. Enter the last date to include in the research window.    | 2024-12-31                                                                               |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |                                                                                          |

### Response

**[*operations.GetIpoCalendarResponse](../../models/operations/getipocalendarresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetSpinoffs

Retrieve information about corporate spinoffs including separation dates, distribution ratios, and details of the newly independent entities.

### Example Usage

<!-- UsageSnippet language="go" operationID="getSpinoffs" method="get" path="/v1/corporate-actions/spinoffs" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New(
        financedev.WithSecurity(components.Security{
            ClientID: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
            ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
        }),
    )

    res, err := s.CorporateActions.GetSpinoffs(ctx, "AAPL", components.TenderOfferIdentifierTypeSymbol, types.MustDateFromString("2020-01-01"), types.MustDateFromString("2020-12-31"))
    if err != nil {
        log.Fatal(err)
    }
    if res.SpinoffsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Type                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Required                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Example                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | The context to use for the request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `identifier`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | `string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Identifier value for the company you're querying. The format depends on `identifierType`:<br/>- `Symbol` — exchange ticker (e.g. `AAPL`).<br/>- `CUSIP` — 9-character U.S./Canadian identifier (e.g. `037833100`).<br/>- `ISIN` — 12-character international identifier (e.g. `US0378331005`).<br/>- `SEDOL` — 7-character UK identifier.<br/>- `Valoren` — Swiss security identifier.<br/>- `FIGI` — Bloomberg Financial Instrument Global Identifier.<br/>- `CompositeFIGI` — country-level composite FIGI.<br/><br/>Must match the kind selected in `identifierType`. | AAPL                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `identifierType`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | [components.TenderOfferIdentifierType](../../models/components/tenderofferidentifiertype.md)                                                                                                                                                                                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Tells the API how to interpret `identifier`. See `TenderOfferIdentifierType` for the full set of supported values and what each one means.                                                                                                                                                                                                                                                                                                                                                                                           | Symbol                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `startDate`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | [types.Date](../../types/date.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Start of the spin-off announcement window, inclusive. Format: `YYYY-MM-DD` (e.g. `2020-01-01`).                                                                                                                                                                                                                                                                                                                                                                                                                                      | 2020-01-01                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `endDate`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | [types.Date](../../types/date.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | End of the spin-off announcement window, inclusive. Format: `YYYY-MM-DD` (e.g. `2020-12-31`).                                                                                                                                                                                                                                                                                                                                                                                                                                        | 2020-12-31                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `opts`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | The options for this request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |

### Response

**[*operations.GetSpinoffsResponse](../../models/operations/getspinoffsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetTenderOffers

Retrieve information about tender offers including offer prices, expiration dates, and terms for acquiring company shares.

### Example Usage

<!-- UsageSnippet language="go" operationID="getTenderOffers" method="get" path="/v1/corporate-actions/tender-offers" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New(
        financedev.WithSecurity(components.Security{
            ClientID: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
            ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
        }),
    )

    res, err := s.CorporateActions.GetTenderOffers(ctx, "AAPL", components.TenderOfferIdentifierTypeSymbol, types.MustDateFromString("2024-01-01"), types.MustDateFromString("2024-12-31"))
    if err != nil {
        log.Fatal(err)
    }
    if res.TenderOffersResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Type                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Required                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Example                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | The context to use for the request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `identifier`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | `string`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Identifier value for the company you're querying. The format depends on `identifierType`:<br/>- `Symbol` — exchange ticker (e.g. `AAPL`).<br/>- `CUSIP` — 9-character U.S./Canadian identifier (e.g. `037833100`).<br/>- `ISIN` — 12-character international identifier (e.g. `US0378331005`).<br/>- `SEDOL` — 7-character UK identifier.<br/>- `Valoren` — Swiss security identifier.<br/>- `FIGI` — Bloomberg Financial Instrument Global Identifier.<br/>- `CompositeFIGI` — country-level composite FIGI.<br/><br/>Must match the kind selected in `identifierType`. | AAPL                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `identifierType`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | [components.TenderOfferIdentifierType](../../models/components/tenderofferidentifiertype.md)                                                                                                                                                                                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Tells the API how to interpret `identifier`. See `TenderOfferIdentifierType` for the full set of supported values and what each one means.                                                                                                                                                                                                                                                                                                                                                                                           | Symbol                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `startDate`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | [types.Date](../../types/date.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Start of the tender-offer announcement window, inclusive. Format: `YYYY-MM-DD` (e.g. `2024-01-01`).                                                                                                                                                                                                                                                                                                                                                                                                                                  | 2024-01-01                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `endDate`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | [types.Date](../../types/date.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | End of the tender-offer announcement window, inclusive. Format: `YYYY-MM-DD` (e.g. `2024-12-31`).                                                                                                                                                                                                                                                                                                                                                                                                                                    | 2024-12-31                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `opts`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | The options for this request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |

### Response

**[*operations.GetTenderOffersResponse](../../models/operations/gettenderoffersresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetSplits

Retrieve historical stock split events including split ratios, execution dates, and pre/post-split price adjustments.

### Example Usage

<!-- UsageSnippet language="go" operationID="getStockSplits" method="get" path="/v1/stock/split" example="default" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New(
        financedev.WithSecurity(components.Security{
            ClientID: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
            ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
        }),
    )

    res, err := s.CorporateActions.GetSplits(ctx, operations.GetStockSplitsRequest{
        Ticker: financedev.Pointer("AAPL"),
        TickersAnyOf: financedev.Pointer("AAPL,TSLA,NVDA"),
        TickerFrom: financedev.Pointer("A"),
        TickerAfter: financedev.Pointer("A"),
        TickerTo: financedev.Pointer("Z"),
        TickerBefore: financedev.Pointer("Z"),
        ExecutionDate: types.MustNewDateFromString("2020-08-31"),
        ExecutionDateFrom: types.MustNewDateFromString("2020-01-01"),
        ExecutionDateAfter: types.MustNewDateFromString("2020-01-01"),
        ExecutionDateTo: types.MustNewDateFromString("2024-12-31"),
        ExecutionDateBefore: types.MustNewDateFromString("2024-12-31"),
        AdjustmentType: operations.AdjustmentTypeForwardSplit.ToPointer(),
        AdjustmentTypes: financedev.Pointer("forward_split,reverse_split"),
        Limit: financedev.Pointer[int64](100),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockSplitsResponse != nil {
        for {
            // handle items

            res, err = res.Next()

            if err != nil {
                // handle error
            }

            if res == nil {
                break
            }
        }
    }
}
```

### Parameters

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `request`                                                                            | [operations.GetStockSplitsRequest](../../models/operations/getstocksplitsrequest.md) | :heavy_check_mark:                                                                   | The request object to use for the request.                                           |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.GetStockSplitsResponse](../../models/operations/getstocksplitsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |