# Company

## Overview

### Available Operations

* [GetExecutives](#getexecutives) - Get Company Executives
* [GetMetrics](#getmetrics) - Get Company Financial Metrics
* [GetPeers](#getpeers) - Get Company Peers
* [GetProfile](#getprofile) - Get Company Profile

## GetExecutives

Retrieve information about company executives and key management personnel including names, titles, compensation, and tenure.

Returns 404 Not Found with error code `NOT_FOUND` when no executive data is available for the specified symbol.

### Example Usage

<!-- UsageSnippet language="go" operationID="getCompanyExecutives" method="get" path="/v1/company/executive" example="default" -->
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

    res, err := s.Company.GetExecutives(ctx, "AAPL")
    if err != nil {
        log.Fatal(err)
    }
    if res.CompanyExecutiveResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `symbol`                                                 | `string`                                                 | :heavy_check_mark:                                       | Stock ticker symbol to research, such as AAPL.           | AAPL                                                     |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.GetCompanyExecutivesResponse](../../models/operations/getcompanyexecutivesresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetMetrics

Retrieve key financial metrics and ratios including market capitalization, P/E ratio, dividend yield, profit margins, and return on equity.

Returns 404 Not Found with error code `NOT_FOUND` when no metrics are available for the specified criteria.

### Example Usage

<!-- UsageSnippet language="go" operationID="getCompanyMetrics" method="get" path="/v1/company/metrics" example="default" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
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

    res, err := s.Company.GetMetrics(ctx, "AAPL", operations.MetricAll)
    if err != nil {
        log.Fatal(err)
    }
    if res.BasicFinancials != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                           | Type                                                                                                                | Required                                                                                                            | Description                                                                                                         | Example                                                                                                             |
| ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                               | [context.Context](https://pkg.go.dev/context#Context)                                                               | :heavy_check_mark:                                                                                                  | The context to use for the request.                                                                                 |                                                                                                                     |
| `symbol`                                                                                                            | `string`                                                                                                            | :heavy_check_mark:                                                                                                  | Stock ticker symbol to research, such as AAPL.                                                                      | AAPL                                                                                                                |
| `metric`                                                                                                            | [operations.Metric](../../models/operations/metric.md)                                                              | :heavy_check_mark:                                                                                                  | Which metric group to return. Currently only `all` is supported — it returns every available metric for the symbol. | all                                                                                                                 |
| `opts`                                                                                                              | [][operations.Option](../../models/operations/option.md)                                                            | :heavy_minus_sign:                                                                                                  | The options for this request.                                                                                       |                                                                                                                     |

### Response

**[*operations.GetCompanyMetricsResponse](../../models/operations/getcompanymetricsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetPeers

Retrieve a list of peer companies within the same industry or sector that are comparable in size and business model.

Returns 404 Not Found with error code `NOT_FOUND` when no peers are available for the specified symbol.

### Example Usage

<!-- UsageSnippet language="go" operationID="getCompanyPeers" method="get" path="/v1/company/peers" example="default" -->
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

    res, err := s.Company.GetPeers(ctx, "AAPL")
    if err != nil {
        log.Fatal(err)
    }
    if res.CompanyPeersResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `symbol`                                                 | `string`                                                 | :heavy_check_mark:                                       | Stock ticker symbol to research, such as AAPL.           | AAPL                                                     |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.GetCompanyPeersResponse](../../models/operations/getcompanypeersresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetProfile

Retrieve comprehensive company information including business description, industry classification, headquarters location, and key identifiers. At least one of symbol, ISIN, or CUSIP must be provided. If all three are omitted, the API returns 400 Bad Request. Response includes masked logo URL for privacy.

At least one of symbol, isin, or cusip is required. Multiple identifiers are accepted.

Returns 404 Not Found with error code `NOT_FOUND` when no company profile matches the supplied identifiers.

### Example Usage

<!-- UsageSnippet language="go" operationID="getCompanyProfile" method="get" path="/v1/company/profile" example="default" -->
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

    res, err := s.Company.GetProfile(ctx, financedev.Pointer("AAPL"), financedev.Pointer("US0378331005"), financedev.Pointer("037833100"))
    if err != nil {
        log.Fatal(err)
    }
    if res.CompanyProfile != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                            | Type                                                                                                                                                                                 | Required                                                                                                                                                                             | Description                                                                                                                                                                          | Example                                                                                                                                                                              |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                | :heavy_check_mark:                                                                                                                                                                   | The context to use for the request.                                                                                                                                                  |                                                                                                                                                                                      |
| `symbol`                                                                                                                                                                             | `*string`                                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                   | Stock ticker symbol, such as AAPL. Optional if ISIN or CUSIP is provided. If symbol, isin, and cusip are all omitted, the API returns 400 Bad Request.                               | AAPL                                                                                                                                                                                 |
| `isin`                                                                                                                                                                               | `*string`                                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                   | International Securities Identification Number. Optional if symbol or CUSIP is provided. If symbol, isin, and cusip are all omitted, the API returns 400 Bad Request.                | US0378331005                                                                                                                                                                         |
| `cusip`                                                                                                                                                                              | `*string`                                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                   | Committee on Uniform Securities Identification Procedures code. Optional if symbol or ISIN is provided. If symbol, isin, and cusip are all omitted, the API returns 400 Bad Request. | 037833100                                                                                                                                                                            |
| `opts`                                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                                             | :heavy_minus_sign:                                                                                                                                                                   | The options for this request.                                                                                                                                                        |                                                                                                                                                                                      |

### Response

**[*operations.GetCompanyProfileResponse](../../models/operations/getcompanyprofileresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |