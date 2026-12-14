# Predictions.Markets

## Overview

### Available Operations

* [GetBaseEvent](#getbaseevent) - Get a base event with its events and each event's contracts
* [ListCategories](#listcategories) - List prediction market categories
* [GetElectionMap](#getelectionmap) - Get every race of an election cycle with its candidates' prices
* [GetEventContracts](#geteventcontracts) - Get an event and all contracts under it
* [Search](#search) - Search contracts, events or base events

## GetBaseEvent

Get a base event with its events and each event's contracts

### Example Usage

<!-- UsageSnippet language="go" operationID="getBaseEvent" method="get" path="/v1/predictions/base-events/{baseEventId}" -->
```go
package main

import(
	"context"
	financedev "github.com/Aries-Financial-inc/finance-dev-go"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New()

    res, err := s.Predictions.Markets.GetBaseEvent(ctx, "UNR")
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `baseEventID`                                            | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      | UNR                                                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.GetBaseEventResponse](../../models/operations/getbaseeventresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 404                | application/json        |
| apierrors.ErrorEnvelope | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ListCategories

The category tree of every category with at least one ACTIVE contract, so each one finds something when passed to search as category. Each level is ordered by name. Read from the search index, which trails the catalogue by seconds.

### Example Usage

<!-- UsageSnippet language="go" operationID="listCategories" method="get" path="/v1/predictions/categories" -->
```go
package main

import(
	"context"
	financedev "github.com/Aries-Financial-inc/finance-dev-go"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New()

    res, err := s.Predictions.Markets.ListCategories(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.ListCategoriesResponse](../../models/operations/listcategoriesresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 502                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetElectionMap

Every Senate, House and governor race of the cycle in all 50 states, with each candidate's latest price and 24-hour change, plus the House-control, Senate-majority and balance-of-power markets, in one response. Built for an election map: poll it with `If-None-Match`.

### Example Usage

<!-- UsageSnippet language="go" operationID="getElectionMap" method="get" path="/v1/predictions/elections/{cycle}/states" -->
```go
package main

import(
	"context"
	financedev "github.com/Aries-Financial-inc/finance-dev-go"
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New()

    res, err := s.Predictions.Markets.GetElectionMap(ctx, operations.GetElectionMapRequest{
        Cycle: 2026,
        State: financedev.Pointer("TX"),
        Office: financedev.Pointer("senate,house"),
        RaceType: financedev.Pointer("general,special"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `request`                                                                            | [operations.GetElectionMapRequest](../../models/operations/getelectionmaprequest.md) | :heavy_check_mark:                                                                   | The request object to use for the request.                                           |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.GetElectionMapResponse](../../models/operations/getelectionmapresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 404                | application/json        |
| apierrors.ErrorEnvelope | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetEventContracts

Get an event and all contracts under it

### Example Usage

<!-- UsageSnippet language="go" operationID="getEventContracts" method="get" path="/v1/predictions/events/{eventId}/contracts" -->
```go
package main

import(
	"context"
	financedev "github.com/Aries-Financial-inc/finance-dev-go"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New()

    res, err := s.Predictions.Markets.GetEventContracts(ctx, "HORC_1126")
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `eventID`                                                | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      | HORC_1126                                                |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.GetEventContractsResponse](../../models/operations/geteventcontractsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 404                | application/json        |
| apierrors.ErrorEnvelope | 500                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## Search

Full-text search over one index of event contracts. Filters always apply to contracts, so with type=events or type=base-events an event or base event is found through its matching contracts: one with none (for example, only DELETED contracts under the default state) is not returned. Contracts under the venue's Conditional category are never returned. The index trails the catalogue by seconds. sortBy picks the order. With `none`, the default, a q match comes first, then symbol ascending, at every level. With `openInterest`, results are ordered by open interest, as of the venue's last daily prices file, each type by its own: type=contracts by the contract's, type=events by the event's total and type=base-events by the base event's total, then each hit's contracts by their own, ties broken by symbol. With q, relevance comes first and open interest breaks ties. Anything the file did not name comes last.

### Example Usage: base-events

<!-- UsageSnippet language="go" operationID="search" method="get" path="/v1/predictions/search" example="base-events" -->
```go
package main

import(
	"context"
	financedev "github.com/Aries-Financial-inc/finance-dev-go"
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New()

    res, err := s.Predictions.Markets.Search(ctx, operations.SearchRequest{
        Q: financedev.Pointer("unemployment june"),
        State: financedev.Pointer("ACTIVE"),
        BaseEventID: financedev.Pointer("UNR"),
        EventID: financedev.Pointer("UNR_0822"),
        Category: financedev.Pointer("Elections > United States House"),
        Page: financedev.Pointer[int64](1),
        PerPage: financedev.Pointer[int64](20),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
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
### Example Usage: contracts

<!-- UsageSnippet language="go" operationID="search" method="get" path="/v1/predictions/search" example="contracts" -->
```go
package main

import(
	"context"
	financedev "github.com/Aries-Financial-inc/finance-dev-go"
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New()

    res, err := s.Predictions.Markets.Search(ctx, operations.SearchRequest{
        Q: financedev.Pointer("unemployment june"),
        State: financedev.Pointer("ACTIVE"),
        BaseEventID: financedev.Pointer("UNR"),
        EventID: financedev.Pointer("UNR_0822"),
        Category: financedev.Pointer("Elections > United States House"),
        Page: financedev.Pointer[int64](1),
        PerPage: financedev.Pointer[int64](20),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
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
### Example Usage: events

<!-- UsageSnippet language="go" operationID="search" method="get" path="/v1/predictions/search" example="events" -->
```go
package main

import(
	"context"
	financedev "github.com/Aries-Financial-inc/finance-dev-go"
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New()

    res, err := s.Predictions.Markets.Search(ctx, operations.SearchRequest{
        Q: financedev.Pointer("unemployment june"),
        State: financedev.Pointer("ACTIVE"),
        BaseEventID: financedev.Pointer("UNR"),
        EventID: financedev.Pointer("UNR_0822"),
        Category: financedev.Pointer("Elections > United States House"),
        Page: financedev.Pointer[int64](1),
        PerPage: financedev.Pointer[int64](20),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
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

| Parameter                                                            | Type                                                                 | Required                                                             | Description                                                          |
| -------------------------------------------------------------------- | -------------------------------------------------------------------- | -------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `ctx`                                                                | [context.Context](https://pkg.go.dev/context#Context)                | :heavy_check_mark:                                                   | The context to use for the request.                                  |
| `request`                                                            | [operations.SearchRequest](../../models/operations/searchrequest.md) | :heavy_check_mark:                                                   | The request object to use for the request.                           |
| `opts`                                                               | [][operations.Option](../../models/operations/option.md)             | :heavy_minus_sign:                                                   | The options for this request.                                        |

### Response

**[*operations.SearchResponse](../../models/operations/searchresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400                     | application/json        |
| apierrors.ErrorEnvelope | 502                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |