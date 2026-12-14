# Ownership

## Overview

### Available Operations

* [Get](#get) - Get Institutional Ownership
* [GetInstitutionalPortfolio](#getinstitutionalportfolio) - Get Institutional Portfolio
* [GetData](#getdata) - Get Company Ownership Data
* [GetFund](#getfund) - Get Fund Ownership Data
* [GetInsiderTransactions](#getinsidertransactions) - Get Insider Transactions

## Get

Retrieve institutional ownership data showing the percentage of shares held by institutional investors and changes over time.

### Example Usage

<!-- UsageSnippet language="go" operationID="getInstitutionalOwnership" method="get" path="/v1/institutional/ownership" example="default" -->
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

    res, err := s.Ownership.Get(ctx, "023135106", types.MustDateFromString("2024-01-01"), types.MustDateFromString("2024-12-31"), financedev.Pointer("TSLA"))
    if err != nil {
        log.Fatal(err)
    }
    if res.InstitutionalOwnershipResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                   | Type                                                                                        | Required                                                                                    | Description                                                                                 | Example                                                                                     |
| ------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| `ctx`                                                                                       | [context.Context](https://pkg.go.dev/context#Context)                                       | :heavy_check_mark:                                                                          | The context to use for the request.                                                         |                                                                                             |
| `cusip`                                                                                     | `string`                                                                                    | :heavy_check_mark:                                                                          | CUSIP security identifier for the security you want institutional ownership for.            | 023135106                                                                                   |
| `from`                                                                                      | [types.Date](../../types/date.md)                                                           | :heavy_check_mark:                                                                          | Start date in YYYY-MM-DD format. Enter the first date to include in the research window.    | 2024-01-01                                                                                  |
| `to`                                                                                        | [types.Date](../../types/date.md)                                                           | :heavy_check_mark:                                                                          | End date in YYYY-MM-DD format. Enter the last date to include in the research window.       | 2024-12-31                                                                                  |
| `symbol`                                                                                    | `*string`                                                                                   | :heavy_minus_sign:                                                                          | Optional stock ticker symbol filter, such as AAPL. Use it to narrow results to one company. | TSLA                                                                                        |
| `opts`                                                                                      | [][operations.Option](../../models/operations/option.md)                                    | :heavy_minus_sign:                                                                          | The options for this request.                                                               |                                                                                             |

### Response

**[*operations.GetInstitutionalOwnershipResponse](../../models/operations/getinstitutionalownershipresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetInstitutionalPortfolio

Retrieve portfolio holdings for institutional investors including hedge funds, mutual funds, and pension funds based on SEC Form 13F filings.

### Example Usage

<!-- UsageSnippet language="go" operationID="getInstitutionalPortfolio" method="get" path="/v1/institutional/portfolio" example="default" -->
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

    res, err := s.Ownership.GetInstitutionalPortfolio(ctx, "0001067983", types.MustDateFromString("2024-01-01"), types.MustDateFromString("2024-12-31"))
    if err != nil {
        log.Fatal(err)
    }
    if res.InstitutionalPortfolioResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              | Example                                                                                  |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |                                                                                          |
| `cik`                                                                                    | `string`                                                                                 | :heavy_check_mark:                                                                       | Central Index Key (CIK) of the institution.                                              | 0001067983                                                                               |
| `from`                                                                                   | [types.Date](../../types/date.md)                                                        | :heavy_check_mark:                                                                       | Start date in YYYY-MM-DD format. Enter the first date to include in the research window. | 2024-01-01                                                                               |
| `to`                                                                                     | [types.Date](../../types/date.md)                                                        | :heavy_check_mark:                                                                       | End date in YYYY-MM-DD format. Enter the last date to include in the research window.    | 2024-12-31                                                                               |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |                                                                                          |

### Response

**[*operations.GetInstitutionalPortfolioResponse](../../models/operations/getinstitutionalportfolioresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetData

Retrieve detailed ownership structure showing percentage stakes held by institutional investors, insiders, and retail shareholders.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOwnershipData" method="get" path="/v1/ownership/data" example="default" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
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

    res, err := s.Ownership.GetData(ctx, "<value>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.OwnershipDataResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `symbol`                                                                                         | `string`                                                                                         | :heavy_check_mark:                                                                               | Stock symbol, such as AAPL. Use it to narrow results to one company.                             |
| `limit`                                                                                          | `*int`                                                                                           | :heavy_minus_sign:                                                                               | Optional maximum number of results to return. Use it to keep ownership lists small for UI views. |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.GetOwnershipDataResponse](../../models/operations/getownershipdataresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetFund

Retrieve mutual fund and ETF ownership data showing which funds hold positions in a specific security and their holding amounts.

### Example Usage

<!-- UsageSnippet language="go" operationID="getFundOwnership" method="get" path="/v1/ownership/fund" example="default" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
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

    res, err := s.Ownership.GetFund(ctx, "<value>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.OwnershipDataResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `symbol`                                                                                         | `string`                                                                                         | :heavy_check_mark:                                                                               | Stock symbol, such as AAPL. Use it to narrow results to one company.                             |
| `limit`                                                                                          | `*int`                                                                                           | :heavy_minus_sign:                                                                               | Optional maximum number of results to return. Use it to keep ownership lists small for UI views. |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.GetFundOwnershipResponse](../../models/operations/getfundownershipresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetInsiderTransactions

Retrieve insider trading activity including purchases, sales, and option exercises by company executives, directors, and major shareholders.

### Example Usage

<!-- UsageSnippet language="go" operationID="getInsiderTransactions" method="get" path="/v1/ownership/insider-transactions" example="default" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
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

    res, err := s.Ownership.GetInsiderTransactions(ctx, "<value>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.InsiderTransactionsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                      | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `ctx`                                                                          | [context.Context](https://pkg.go.dev/context#Context)                          | :heavy_check_mark:                                                             | The context to use for the request.                                            |
| `symbol`                                                                       | `string`                                                                       | :heavy_check_mark:                                                             | Stock symbol, such as AAPL. Use it to narrow results to one company.           |
| `from`                                                                         | [*types.Date](../../types/date.md)                                             | :heavy_minus_sign:                                                             | Optional start date in YYYY-MM-DD format. Use it to begin the research window. |
| `to`                                                                           | [*types.Date](../../types/date.md)                                             | :heavy_minus_sign:                                                             | Optional end date in YYYY-MM-DD format. Use it to end the research window.     |
| `opts`                                                                         | [][operations.Option](../../models/operations/option.md)                       | :heavy_minus_sign:                                                             | The options for this request.                                                  |

### Response

**[*operations.GetInsiderTransactionsResponse](../../models/operations/getinsidertransactionsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |