# Predictions.Orders

## Overview

### Available Operations

* [List](#list) - List current prediction orders
* [Place](#place) - Place prediction order
* [ListHistory](#listhistory) - List prediction order history
* [ListMassCancels](#listmasscancels) - List prediction mass cancels
* [MassCancel](#masscancel) - Mass cancel prediction orders
* [GetMassCancel](#getmasscancel) - Get prediction mass cancel
* [GetOrder](#getorder) - Get prediction order
* [Replace](#replace) - Replace prediction order
* [Cancel](#cancel) - Cancel prediction order

## List

**Closed beta.** Available only to accounts enrolled in the prediction-market orders closed beta. Returns the account's current orders, newest first, one page at a time: every order still open, however old (a GTC order), plus every order created or closed since the trading day rolled over at 17:00 America/Chicago. Older orders are read with List Prediction Order History.

### Example Usage

<!-- UsageSnippet language="go" operationID="listPredictionOrders" method="get" path="/v1/predictions/orders" -->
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

    res, err := s.Predictions.Orders.List(ctx, operations.ListPredictionOrdersRequest{
        Status: financedev.Pointer("open"),
        AccountID: "ACCOUNT-0001",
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

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `request`                                                                                        | [operations.ListPredictionOrdersRequest](../../models/operations/listpredictionordersrequest.md) | :heavy_check_mark:                                                                               | The request object to use for the request.                                                       |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.ListPredictionOrdersResponse](../../models/operations/listpredictionordersresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.PredOrdersErrorEnvelope | 400                               | application/json                  |
| apierrors.Unauthorized            | 401                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 500                               | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## Place

**Closed beta.** Available only to accounts enrolled in the prediction-market orders closed beta. Places a prediction-market order for the authenticated user. Returns `202` as soon as the order is on its way to the venue, normally in state `pending_new`. Read the venue's answer back with Get Prediction Order.

### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="placePredictionOrder" method="post" path="/v1/predictions/orders" example="flat_message" -->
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

    res, err := s.Predictions.Orders.Place(ctx, components.PredOrdersPlaceOrderRequest{
        AccountID: "ACCOUNT-0001",
        ClientOrderRef: financedev.Pointer("7d1c8e0a-4b8f-4e3a-9f43-2a6b1d0c9e11"),
        OrderType: components.OrderTypeLimit,
        Outcome: components.PredOrdersPlaceOrderRequestOutcomeYes,
        Price: financedev.Pointer("0.54"),
        Quantity: "10",
        Side: components.PredOrdersPlaceOrderRequestSideBuy,
        StopPx: financedev.Pointer("0.50"),
        Symbol: "HORC_1126_Republican",
        TimeInForce: components.PredOrdersPlaceOrderRequestTimeInForceDay,
    }, financedev.Pointer("7d1c8e0a-4b8f-4e3a-9f43-2a6b1d0c9e11"))
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="placePredictionOrder" method="post" path="/v1/predictions/orders" example="flat_with_codes" -->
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

    res, err := s.Predictions.Orders.Place(ctx, components.PredOrdersPlaceOrderRequest{
        AccountID: "ACCOUNT-0001",
        ClientOrderRef: financedev.Pointer("7d1c8e0a-4b8f-4e3a-9f43-2a6b1d0c9e11"),
        OrderType: components.OrderTypeLimit,
        Outcome: components.PredOrdersPlaceOrderRequestOutcomeYes,
        Price: financedev.Pointer("0.54"),
        Quantity: "10",
        Side: components.PredOrdersPlaceOrderRequestSideBuy,
        StopPx: financedev.Pointer("0.50"),
        Symbol: "HORC_1126_Republican",
        TimeInForce: components.PredOrdersPlaceOrderRequestTimeInForceDay,
    }, financedev.Pointer("7d1c8e0a-4b8f-4e3a-9f43-2a6b1d0c9e11"))
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="placePredictionOrder" method="post" path="/v1/predictions/orders" example="nested_error_object" -->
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

    res, err := s.Predictions.Orders.Place(ctx, components.PredOrdersPlaceOrderRequest{
        AccountID: "ACCOUNT-0001",
        ClientOrderRef: financedev.Pointer("7d1c8e0a-4b8f-4e3a-9f43-2a6b1d0c9e11"),
        OrderType: components.OrderTypeLimit,
        Outcome: components.PredOrdersPlaceOrderRequestOutcomeYes,
        Price: financedev.Pointer("0.54"),
        Quantity: "10",
        Side: components.PredOrdersPlaceOrderRequestSideBuy,
        StopPx: financedev.Pointer("0.50"),
        Symbol: "HORC_1126_Republican",
        TimeInForce: components.PredOrdersPlaceOrderRequestTimeInForceDay,
    }, financedev.Pointer("7d1c8e0a-4b8f-4e3a-9f43-2a6b1d0c9e11"))
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                         | Type                                                                                                                                                                                                                                                              | Required                                                                                                                                                                                                                                                          | Description                                                                                                                                                                                                                                                       | Example                                                                                                                                                                                                                                                           |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                             | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                             | :heavy_check_mark:                                                                                                                                                                                                                                                | The context to use for the request.                                                                                                                                                                                                                               |                                                                                                                                                                                                                                                                   |
| `body`                                                                                                                                                                                                                                                            | [components.PredOrdersPlaceOrderRequest](../../models/components/predordersplaceorderrequest.md)                                                                                                                                                                  | :heavy_check_mark:                                                                                                                                                                                                                                                | N/A                                                                                                                                                                                                                                                               |                                                                                                                                                                                                                                                                   |
| `idempotencyKey`                                                                                                                                                                                                                                                  | `*string`                                                                                                                                                                                                                                                         | :heavy_minus_sign:                                                                                                                                                                                                                                                | Makes a retry safe. A placement repeating a key you already used returns the order that key placed and places nothing new. The same key with different order terms returns `400` `INVALID_ORDER`. Without it, every request is a new order. Send it at most once. | 7d1c8e0a-4b8f-4e3a-9f43-2a6b1d0c9e11                                                                                                                                                                                                                              |
| `opts`                                                                                                                                                                                                                                                            | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                          | :heavy_minus_sign:                                                                                                                                                                                                                                                | The options for this request.                                                                                                                                                                                                                                     |                                                                                                                                                                                                                                                                   |

### Response

**[*operations.PlacePredictionOrderResponse](../../models/operations/placepredictionorderresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.Unauthorized            | 401                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 400, 409, 429                     | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 500, 503, 504                     | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## ListHistory

**Closed beta.** Available only to accounts enrolled in the prediction-market orders closed beta. Returns every order on the account, newest first, one page at a time, optionally bounded by creation time.

### Example Usage

<!-- UsageSnippet language="go" operationID="listPredictionOrderHistory" method="get" path="/v1/predictions/orders/history" -->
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

    res, err := s.Predictions.Orders.ListHistory(ctx, operations.ListPredictionOrderHistoryRequest{
        Status: financedev.Pointer("open"),
        AccountID: "ACCOUNT-0001",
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

| Parameter                                                                                                    | Type                                                                                                         | Required                                                                                                     | Description                                                                                                  |
| ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                        | :heavy_check_mark:                                                                                           | The context to use for the request.                                                                          |
| `request`                                                                                                    | [operations.ListPredictionOrderHistoryRequest](../../models/operations/listpredictionorderhistoryrequest.md) | :heavy_check_mark:                                                                                           | The request object to use for the request.                                                                   |
| `opts`                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                     | :heavy_minus_sign:                                                                                           | The options for this request.                                                                                |

### Response

**[*operations.ListPredictionOrderHistoryResponse](../../models/operations/listpredictionorderhistoryresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.PredOrdersErrorEnvelope | 400                               | application/json                  |
| apierrors.Unauthorized            | 401                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 500                               | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## ListMassCancels

**Closed beta.** Available only to accounts enrolled in the prediction-market orders closed beta. Returns the account's mass cancels, newest first, one page at a time.

### Example Usage

<!-- UsageSnippet language="go" operationID="listPredictionMassCancels" method="get" path="/v1/predictions/orders/mass-cancels" -->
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

    res, err := s.Predictions.Orders.ListMassCancels(ctx, "ACCOUNT-0001", financedev.Pointer[int64](50), nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                     | Type                                                          | Required                                                      | Description                                                   | Example                                                       |
| ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- |
| `ctx`                                                         | [context.Context](https://pkg.go.dev/context#Context)         | :heavy_check_mark:                                            | The context to use for the request.                           |                                                               |
| `accountID`                                                   | `string`                                                      | :heavy_check_mark:                                            | The account. Every order on it is covered, whoever placed it. | ACCOUNT-0001                                                  |
| `limit`                                                       | `*int64`                                                      | :heavy_minus_sign:                                            | Mass cancels per page. Values above 200 are clamped to 200.   |                                                               |
| `cursor`                                                      | `*string`                                                     | :heavy_minus_sign:                                            | `nextCursor` from the previous page.                          |                                                               |
| `opts`                                                        | [][operations.Option](../../models/operations/option.md)      | :heavy_minus_sign:                                            | The options for this request.                                 |                                                               |

### Response

**[*operations.ListPredictionMassCancelsResponse](../../models/operations/listpredictionmasscancelsresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.PredOrdersErrorEnvelope | 400                               | application/json                  |
| apierrors.Unauthorized            | 401                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 500                               | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## MassCancel

**Closed beta.** Available only to accounts enrolled in the prediction-market orders closed beta. Cancels every working order on an account, or only those in one contract, in one request to the venue. Returns `202` with the request, normally `pending`. A `202` does not mean any order is canceled: each order the venue cancels arrives as an ordinary order update.

### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="massCancelPredictionOrders" method="post" path="/v1/predictions/orders/mass-cancels" example="flat_message" -->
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

    res, err := s.Predictions.Orders.MassCancel(ctx, components.PredOrdersMassCancelRequest{
        AccountID: "ACCOUNT-0001",
        Symbol: financedev.Pointer("HORC_1126_Republican"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="massCancelPredictionOrders" method="post" path="/v1/predictions/orders/mass-cancels" example="flat_with_codes" -->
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

    res, err := s.Predictions.Orders.MassCancel(ctx, components.PredOrdersMassCancelRequest{
        AccountID: "ACCOUNT-0001",
        Symbol: financedev.Pointer("HORC_1126_Republican"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="massCancelPredictionOrders" method="post" path="/v1/predictions/orders/mass-cancels" example="nested_error_object" -->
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

    res, err := s.Predictions.Orders.MassCancel(ctx, components.PredOrdersMassCancelRequest{
        AccountID: "ACCOUNT-0001",
        Symbol: financedev.Pointer("HORC_1126_Republican"),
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

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `request`                                                                                        | [components.PredOrdersMassCancelRequest](../../models/components/predordersmasscancelrequest.md) | :heavy_check_mark:                                                                               | The request object to use for the request.                                                       |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.MassCancelPredictionOrdersResponse](../../models/operations/masscancelpredictionordersresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.Unauthorized            | 401                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 400, 429                          | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 500, 503, 504                     | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## GetMassCancel

**Closed beta.** Available only to accounts enrolled in the prediction-market orders closed beta. Returns one mass cancel and the venue's answer to it. The orders it canceled carry its `massCancelId` in their events.

### Example Usage

<!-- UsageSnippet language="go" operationID="getPredictionMassCancel" method="get" path="/v1/predictions/orders/mass-cancels/{massCancelId}" -->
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

    res, err := s.Predictions.Orders.GetMassCancel(ctx, "97599149-c654-4879-ab4b-aaac771b2949", "ACCOUNT-0001")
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
| `massCancelID`                                           | `string`                                                 | :heavy_check_mark:                                       | N/A                                                      |                                                          |
| `accountID`                                              | `string`                                                 | :heavy_check_mark:                                       | The account the mass cancel was sent for.                | ACCOUNT-0001                                             |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.GetPredictionMassCancelResponse](../../models/operations/getpredictionmasscancelresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.Unauthorized            | 401                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 400, 404                          | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 500                               | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## GetOrder

**Closed beta.** Available only to accounts enrolled in the prediction-market orders closed beta. Returns one order on the account together with every fill against it and every step of its history.

### Example Usage

<!-- UsageSnippet language="go" operationID="getPredictionOrder" method="get" path="/v1/predictions/orders/{orderId}" -->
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

    res, err := s.Predictions.Orders.GetOrder(ctx, "26cc5dad-e417-4e9f-acfd-09d65e80b551", "ACCOUNT-0001")
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                               | Type                                                                    | Required                                                                | Description                                                             | Example                                                                 |
| ----------------------------------------------------------------------- | ----------------------------------------------------------------------- | ----------------------------------------------------------------------- | ----------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| `ctx`                                                                   | [context.Context](https://pkg.go.dev/context#Context)                   | :heavy_check_mark:                                                      | The context to use for the request.                                     |                                                                         |
| `orderID`                                                               | `string`                                                                | :heavy_check_mark:                                                      | `orderId` returned by Place Prediction Order or List Prediction Orders. |                                                                         |
| `accountID`                                                             | `string`                                                                | :heavy_check_mark:                                                      | The account the order is on.                                            | ACCOUNT-0001                                                            |
| `opts`                                                                  | [][operations.Option](../../models/operations/option.md)                | :heavy_minus_sign:                                                      | The options for this request.                                           |                                                                         |

### Response

**[*operations.GetPredictionOrderResponse](../../models/operations/getpredictionorderresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.Unauthorized            | 401                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 404                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 500                               | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## Replace

**Closed beta.** Available only to accounts enrolled in the prediction-market orders closed beta. Amends a working order's terms. Returns `202` with the order and its amend outstanding (`pendingAction` `replace`). The order keeps its working terms until the venue confirms; if the venue refuses, they stay as they were and the reason is on the order.

### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="replacePredictionOrder" method="patch" path="/v1/predictions/orders/{orderId}" example="flat_message" -->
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

    res, err := s.Predictions.Orders.Replace(ctx, "921c6861-f62f-49f2-9f94-5cc33496c5be", components.PredOrdersReplaceOrderRequest{
        AccountID: "ACCOUNT-0001",
        Price: financedev.Pointer("0.45"),
        Quantity: financedev.Pointer("20"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="replacePredictionOrder" method="patch" path="/v1/predictions/orders/{orderId}" example="flat_with_codes" -->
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

    res, err := s.Predictions.Orders.Replace(ctx, "47bb47c0-3414-4b7a-9d44-6ade2d5c0f4d", components.PredOrdersReplaceOrderRequest{
        AccountID: "ACCOUNT-0001",
        Price: financedev.Pointer("0.45"),
        Quantity: financedev.Pointer("20"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="replacePredictionOrder" method="patch" path="/v1/predictions/orders/{orderId}" example="nested_error_object" -->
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

    res, err := s.Predictions.Orders.Replace(ctx, "ac743bd7-eca0-4de3-8850-ff3e84165bec", components.PredOrdersReplaceOrderRequest{
        AccountID: "ACCOUNT-0001",
        Price: financedev.Pointer("0.45"),
        Quantity: financedev.Pointer("20"),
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

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `orderID`                                                                                            | `string`                                                                                             | :heavy_check_mark:                                                                                   | `orderId` returned by Place Prediction Order or List Prediction Orders.                              |
| `body`                                                                                               | [components.PredOrdersReplaceOrderRequest](../../models/components/predordersreplaceorderrequest.md) | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.ReplacePredictionOrderResponse](../../models/operations/replacepredictionorderresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.Unauthorized            | 401                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 400, 404, 409, 429                | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 500, 503, 504                     | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |

## Cancel

**Closed beta.** Available only to accounts enrolled in the prediction-market orders closed beta. Cancels a working order in full; the venue has no partial cancel. Returns `202` with the order and its cancel outstanding (`pendingAction` `cancel`). Whether the venue canceled it arrives as an order update.

### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="cancelPredictionOrder" method="post" path="/v1/predictions/orders/{orderId}/cancel" example="flat_message" -->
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

    res, err := s.Predictions.Orders.Cancel(ctx, "b96f4fb8-14e1-472d-8996-8ad676e6baed", components.PredOrdersCancelOrderRequest{
        AccountID: "ACCOUNT-0001",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="cancelPredictionOrder" method="post" path="/v1/predictions/orders/{orderId}/cancel" example="flat_with_codes" -->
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

    res, err := s.Predictions.Orders.Cancel(ctx, "bbc50f07-2a0f-411a-b275-427d01e5593e", components.PredOrdersCancelOrderRequest{
        AccountID: "ACCOUNT-0001",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="cancelPredictionOrder" method="post" path="/v1/predictions/orders/{orderId}/cancel" example="nested_error_object" -->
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

    res, err := s.Predictions.Orders.Cancel(ctx, "28fa94ca-8efa-47cc-b2c2-c77b0901c7c8", components.PredOrdersCancelOrderRequest{
        AccountID: "ACCOUNT-0001",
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

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `orderID`                                                                                          | `string`                                                                                           | :heavy_check_mark:                                                                                 | `orderId` returned by Place Prediction Order or List Prediction Orders.                            |
| `body`                                                                                             | [components.PredOrdersCancelOrderRequest](../../models/components/predorderscancelorderrequest.md) | :heavy_check_mark:                                                                                 | N/A                                                                                                |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.CancelPredictionOrderResponse](../../models/operations/cancelpredictionorderresponse.md), error**

### Errors

| Error Type                        | Status Code                       | Content Type                      |
| --------------------------------- | --------------------------------- | --------------------------------- |
| apierrors.Unauthorized            | 401                               | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 400, 404, 409, 429                | application/json                  |
| apierrors.PredOrdersErrorEnvelope | 500, 503, 504                     | application/json                  |
| apierrors.APIError                | 4XX, 5XX                          | \*/\*                             |