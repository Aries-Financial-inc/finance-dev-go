# Orders

## Overview

### Available Operations

* [Place](#place) - Place an order
* [Cancel](#cancel) - Cancel an order
* [Preview](#preview) - Preview order
* [Replace](#replace) - Replace an order
* [ListActive](#listactive) - List active orders (v2)
* [ListHistory](#listhistory) - List order history (v2)
* [PlaceAdvancedOrder](#placeadvancedorder) - Place an advanced order

## Place

Place an equity or option order. The order type is automatically determined:
- No `legs` array = Equity order
- 1 leg in `legs` array = Single-leg option order
- 2-4 legs in `legs` array = Multi-leg option order

Option and multi-leg orders only support `DAY` and `GTC` for `timeInForce`.

If you send an OSI option symbol in `symbol` and omit `legs`, the backend derives a single option leg automatically.

Price precision validation:
- `LIMIT` validates `price`
- `STOP` validates `stopPrice`
- `STOP_LIMIT` validates both
- Decimal inputs support up to 5 digits after the decimal point.

### Example Usage: equityLimit

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="equityLimit" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: equityMarket

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="equityMarket" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumMarket,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="flat" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="flat_message" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="flat_string" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="flat_with_codes" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="nested" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_bad_request

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="nested_bad_request" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="nested_error_object" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_shared_http_error

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="nested_shared_http_error" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: service_unavailable

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="service_unavailable" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: singleLegCall

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="singleLegCall" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumOpt,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                },
            },
            Price: financedev.Pointer("5.50"),
            Qty: "1",
            Side: components.OrderSideEnumBuy,
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: verticalSpread

<!-- UsageSnippet language="go" operationID="placeOrder" method="post" path="/v1/orders" example="verticalSpread" -->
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

    res, err := s.Orders.Place(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumOpt,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                },
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumOpt,
                    Side: components.OrdLegSideSell,
                    StrikePrice: financedev.Pointer("155.00"),
                },
            },
            Price: financedev.Pointer("2.50"),
            Qty: "1",
            Side: components.OrderSideEnumBuy,
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.OrdResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `request`                                                                          | [components.PlaceOrdRequestUnion](../../models/components/placeordrequestunion.md) | :heavy_check_mark:                                                                 | The request object to use for the request.                                         |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.PlaceOrderResponse](../../models/operations/placeorderresponse.md), error**

### Errors

| Error Type                            | Status Code                           | Content Type                          |
| ------------------------------------- | ------------------------------------- | ------------------------------------- |
| apierrors.BadRequest                  | 400                                   | application/json                      |
| apierrors.Unauthorized                | 401                                   | application/json                      |
| apierrors.Forbidden                   | 403                                   | application/json                      |
| apierrors.NotFound                    | 404                                   | application/json                      |
| apierrors.InternalServerError         | 500                                   | application/json                      |
| apierrors.AuthenticationErrorEnvelope | 503, 504                              | application/json                      |
| apierrors.APIError                    | 4XX, 5XX                              | \*/\*                                 |

## Cancel

Cancel an existing order by original client order ID. For option cancels, you can provide the option fields directly or send an OSI option symbol in `symbol` and let the backend derive the option instrument fields.

**Order ownership:** `origClOrdId` must be an order on `accountId`. If it is not (an unknown ID, or an order on another account), the request is not sent to the broker and returns `400` with `error.code` `INVALID_ORIG_CL_ORD_ID`. An order placed or replaced moments earlier may not be recognized yet; the API waits briefly for it before rejecting. If ownership cannot be verified, the request returns `503` (`SERVICE_UNAVAILABLE`) and is not sent; retry later.

### Example Usage: cancelEquity

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="cancelEquity" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest2(
        components.CancelOrdRequest2{
            OrigClOrdID: "ORDER-123456",
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            Symbol: "AAPL",
            TradingAccountID: "TEST-ACCOUNT-001",
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: cancelOption

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="cancelOption" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest2(
        components.CancelOrdRequest2{
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-789012",
            PutCall: components.CancelOrdRequestPutCall2Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumOpt.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: "TEST-ACCOUNT-001",
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="flat" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest2(
        components.CancelOrdRequest2{
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-123456",
            PutCall: components.CancelOrdRequestPutCall2Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: "TEST-ACCOUNT-001",
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="flat_message" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest1(
        components.CancelOrdRequest1{
            AccountID: "<id>",
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-123456",
            PutCall: components.CancelOrdRequestPutCall1Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="flat_string" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest1(
        components.CancelOrdRequest1{
            AccountID: "<id>",
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-123456",
            PutCall: components.CancelOrdRequestPutCall1Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="flat_with_codes" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest2(
        components.CancelOrdRequest2{
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-123456",
            PutCall: components.CancelOrdRequestPutCall2Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: "TEST-ACCOUNT-001",
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="nested" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest2(
        components.CancelOrdRequest2{
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-123456",
            PutCall: components.CancelOrdRequestPutCall2Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: "TEST-ACCOUNT-001",
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_bad_request

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="nested_bad_request" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest1(
        components.CancelOrdRequest1{
            AccountID: "<id>",
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-123456",
            PutCall: components.CancelOrdRequestPutCall1Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="nested_error_object" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest2(
        components.CancelOrdRequest2{
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-123456",
            PutCall: components.CancelOrdRequestPutCall2Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: "TEST-ACCOUNT-001",
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_shared_http_error

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="nested_shared_http_error" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest1(
        components.CancelOrdRequest1{
            AccountID: "<id>",
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-123456",
            PutCall: components.CancelOrdRequestPutCall1Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: service_unavailable

<!-- UsageSnippet language="go" operationID="cancelOrder" method="post" path="/v1/orders/cancel" example="service_unavailable" -->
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

    res, err := s.Orders.Cancel(ctx, components.CreateCancelOrdRequestUnionCancelOrdRequest1(
        components.CancelOrdRequest1{
            AccountID: "<id>",
            Maturity: types.MustNewDateFromString("2025-01-17"),
            OrigClOrdID: "ORDER-123456",
            PutCall: components.CancelOrdRequestPutCall1Call.ToPointer(),
            SecurityType: components.SecurityTypeEnumCs.ToPointer(),
            Side: components.OrderSideEnumBuy,
            StrikePrice: financedev.Pointer("150.00"),
            Symbol: "AAPL",
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.CancelOrdResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `request`                                                                            | [components.CancelOrdRequestUnion](../../models/components/cancelordrequestunion.md) | :heavy_check_mark:                                                                   | The request object to use for the request.                                           |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.CancelOrderResponse](../../models/operations/cancelorderresponse.md), error**

### Errors

| Error Type                            | Status Code                           | Content Type                          |
| ------------------------------------- | ------------------------------------- | ------------------------------------- |
| apierrors.BadRequest                  | 400                                   | application/json                      |
| apierrors.Unauthorized                | 401                                   | application/json                      |
| apierrors.Forbidden                   | 403                                   | application/json                      |
| apierrors.NotFound                    | 404                                   | application/json                      |
| apierrors.InternalServerError         | 500                                   | application/json                      |
| apierrors.AuthenticationErrorEnvelope | 503, 504                              | application/json                      |
| apierrors.APIError                    | 4XX, 5XX                              | \*/\*                                 |

## Preview

Preview an order to calculate estimated cost, fees, buying power impact, and option requirements before placing. Uses the same request body as Place Order (PlaceOrdRequest), including the same option `timeInForce` restrictions, OSI-symbol support, and price-precision validation.

### Example Usage: equityLimit

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="equityLimit" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: equityMarket

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="equityMarket" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumMarket,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: equityPreview

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="equityPreview" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="flat" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="flat_message" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="flat_string" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="flat_with_codes" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: multiLegSpread

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="multiLegSpread" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumOpt,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                },
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumOpt,
                    Side: components.OrdLegSideSell,
                    StrikePrice: financedev.Pointer("155.00"),
                },
            },
            Price: financedev.Pointer("2.50"),
            Qty: "1",
            Side: components.OrderSideEnumBuy,
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="nested" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_bad_request

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="nested_bad_request" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="nested_error_object" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_shared_http_error

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="nested_shared_http_error" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: optionOrder

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="optionOrder" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumOpt,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                },
            },
            Price: financedev.Pointer("5.50"),
            Qty: "1",
            Side: components.OrderSideEnumBuy,
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: optionPreview

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="optionPreview" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(
        components.PlaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```
### Example Usage: service_unavailable

<!-- UsageSnippet language="go" operationID="previewOrder" method="post" path="/v1/orders/preview" example="service_unavailable" -->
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

    res, err := s.Orders.Preview(ctx, components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(
        components.PlaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            Price: financedev.Pointer("150.00"),
            Qty: "10",
            Side: components.OrderSideEnumBuy,
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay,
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit,
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.PreviewOrderResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `request`                                                                          | [components.PlaceOrdRequestUnion](../../models/components/placeordrequestunion.md) | :heavy_check_mark:                                                                 | The request object to use for the request.                                         |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.PreviewOrderResponse](../../models/operations/previeworderresponse.md), error**

### Errors

| Error Type                            | Status Code                           | Content Type                          |
| ------------------------------------- | ------------------------------------- | ------------------------------------- |
| apierrors.BadRequest                  | 400                                   | application/json                      |
| apierrors.Unauthorized                | 401                                   | application/json                      |
| apierrors.Forbidden                   | 403                                   | application/json                      |
| apierrors.NotFound                    | 404                                   | application/json                      |
| apierrors.InternalServerError         | 500                                   | application/json                      |
| apierrors.AuthenticationErrorEnvelope | 503, 504                              | application/json                      |
| apierrors.APIError                    | 4XX, 5XX                              | \*/\*                                 |

## Replace

Replace/modify an existing order (change quantity, price, or time in force). **ID cycling:** a successful replace returns a new `clOrdId`. Use that new ID as `origClOrdId` for any further replaces of this order — the previous ID is no longer valid once replaced.

For single-leg options, you can send the option fields directly, put them inside the single leg, or send an OSI option symbol in `symbol` and let the backend derive the instrument. Multi-leg replaces must pass `legs` explicitly.

Price precision validation:
- `LIMIT` validates `price`
- `STOP` validates `stopPrice`
- `STOP_LIMIT` validates both
- Decimal inputs support up to 5 digits after the decimal point.

**Order ownership:** `origClOrdId` must be an order on `accountId`. If it is not (an unknown ID, or an order on another account), the request is not sent to the broker and returns `400` with `error.code` `INVALID_ORIG_CL_ORD_ID`. An order placed or replaced moments earlier may not be recognized yet; the API waits briefly for it before rejecting. If ownership cannot be verified, the request returns `503` (`SERVICE_UNAVAILABLE`) and is not sent; retry later.

### Example Usage: changePrice

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="changePrice" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest2(
        components.ReplaceOrdRequest2{
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("10"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: changeQuantity

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="changeQuantity" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest2(
        components.ReplaceOrdRequest2{
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("150.00"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="flat" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest1(
        components.ReplaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="flat_message" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest2(
        components.ReplaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="flat_string" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest1(
        components.ReplaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="flat_with_codes" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest1(
        components.ReplaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="nested" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest2(
        components.ReplaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_bad_request

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="nested_bad_request" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest1(
        components.ReplaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="nested_error_object" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest1(
        components.ReplaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_shared_http_error

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="nested_shared_http_error" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest2(
        components.ReplaceOrdRequest2{
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: "TEST-ACCOUNT-001",
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: service_unavailable

<!-- UsageSnippet language="go" operationID="replaceOrder" method="post" path="/v1/orders/replace" example="service_unavailable" -->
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

    res, err := s.Orders.Replace(ctx, components.CreateReplaceOrdRequestUnionReplaceOrdRequest1(
        components.ReplaceOrdRequest1{
            AccountID: "<id>",
            Currency: financedev.Pointer("USD"),
            Legs: []components.OrdLeg{
                components.OrdLeg{
                    Maturity: types.MustNewDateFromString("2025-01-17"),
                    PositionEffect: components.OrdLegPositionEffectOpen,
                    PutCall: components.OrdLegPutCallCall.ToPointer(),
                    RatioQty: "1",
                    SecurityType: components.SecurityTypeEnumCs,
                    Side: components.OrdLegSideBuy,
                    StrikePrice: financedev.Pointer("150.00"),
                    Symbol: financedev.Pointer("AAPL"),
                },
            },
            OrigClOrdID: "ORDER-123456",
            Price: financedev.Pointer("148.50"),
            Qty: financedev.Pointer("20"),
            Side: components.OrderSideEnumBuy.ToPointer(),
            StopPrice: financedev.Pointer("145.00"),
            Symbol: "AAPL",
            TimeInForce: components.OrderRequestTimeInForceEnumDay.ToPointer(),
            TradingAccountID: financedev.Pointer("TEST-ACCOUNT-001"),
            Type: components.OrderTypeEnumLimit.ToPointer(),
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.ReplaceOrdResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                              | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `ctx`                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                  | :heavy_check_mark:                                                                     | The context to use for the request.                                                    |
| `request`                                                                              | [components.ReplaceOrdRequestUnion](../../models/components/replaceordrequestunion.md) | :heavy_check_mark:                                                                     | The request object to use for the request.                                             |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.ReplaceOrderResponse](../../models/operations/replaceorderresponse.md), error**

### Errors

| Error Type                            | Status Code                           | Content Type                          |
| ------------------------------------- | ------------------------------------- | ------------------------------------- |
| apierrors.BadRequest                  | 400                                   | application/json                      |
| apierrors.Unauthorized                | 401                                   | application/json                      |
| apierrors.Forbidden                   | 403                                   | application/json                      |
| apierrors.NotFound                    | 404                                   | application/json                      |
| apierrors.InternalServerError         | 500                                   | application/json                      |
| apierrors.AuthenticationErrorEnvelope | 503, 504                              | application/json                      |
| apierrors.APIError                    | 4XX, 5XX                              | \*/\*                                 |

## ListActive

Returns active orders (open orders plus today's terminal activity) from the orders v2 cache only. There is no database fallback.

Pagination uses an opaque int64 cursor: omit cursor or send 0 for the first page, then send nextCursor while it is present. The final page omits nextCursor. Each order uses the same domain shape as WebSocket account updates.

### Example Usage

<!-- UsageSnippet language="go" operationID="listActiveOrders" method="get" path="/v2/accounts/{id}/orders" -->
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

    res, err := s.Orders.ListActive(ctx, "TEST-ACCOUNT-001", financedev.Pointer[int64](50), financedev.Pointer[int64](0))
    if err != nil {
        log.Fatal(err)
    }
    if res.GetOrdersV2Response != nil {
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

| Parameter                                                                                                                                                          | Type                                                                                                                                                               | Required                                                                                                                                                           | Description                                                                                                                                                        | Example                                                                                                                                                            |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                                                                                              | :heavy_check_mark:                                                                                                                                                 | The context to use for the request.                                                                                                                                |                                                                                                                                                                    |
| `id`                                                                                                                                                               | `string`                                                                                                                                                           | :heavy_check_mark:                                                                                                                                                 | Account ID whose active orders you want to read. Use the account identifier from the user's account list or trading setup.                                         | TEST-ACCOUNT-001                                                                                                                                                   |
| `limit`                                                                                                                                                            | `*int64`                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                 | Maximum number of orders to return in this page. Use smaller values for UI lists and larger values for back-office exports. Default is 50; maximum is 500.         | 50                                                                                                                                                                 |
| `cursor`                                                                                                                                                           | `*int64`                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                 | Opaque pagination cursor. Send `0` (or omit) for the first page; pass the previous response's `nextCursor` for subsequent pages. Stop when `nextCursor` is absent. | 0                                                                                                                                                                  |
| `opts`                                                                                                                                                             | [][operations.Option](../../models/operations/option.md)                                                                                                           | :heavy_minus_sign:                                                                                                                                                 | The options for this request.                                                                                                                                      |                                                                                                                                                                    |

### Response

**[*operations.ListActiveOrdersResponse](../../models/operations/listactiveordersresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## ListHistory

Date-range query against **PostgreSQL** only (no `source` parameter). `from` is required; `to` defaults to the current time truncated to the minute (UTC). The server caps the window at **90 days**.

Results are ordered and filtered by `order_created_at` (keyset pagination uses the row `id` for correctness). Rows with `SUPERSEDED` status and rows with `failed_flag = true` are excluded.

Set `exclude_today=true` to narrow `to` to just before midnight **America/New_York**, omitting today's activity (already returned by **GET /v2/accounts/{id}/orders**).

**Pagination:** Same opaque `int64` cursor contract as active orders when reading from DB — `cursor=0` first, then `nextCursor` while it is present. The final page omits `nextCursor`.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrderHistory" method="get" path="/v2/accounts/{id}/orders/history" -->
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

    res, err := s.Orders.ListHistory(ctx, operations.ListOrderHistoryRequest{
        ID: "TEST-ACCOUNT-001",
        From: types.MustTimeFromString("2026-01-01T00:00:00Z"),
        To: types.MustNewTimeFromString("2026-01-31T00:00:00Z"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.GetOrdersV2Response != nil {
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

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |
| `request`                                                                                | [operations.ListOrderHistoryRequest](../../models/operations/listorderhistoryrequest.md) | :heavy_check_mark:                                                                       | The request object to use for the request.                                               |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.ListOrderHistoryResponse](../../models/operations/listorderhistoryresponse.md), error**

### Errors

| Error Type                       | Status Code                      | Content Type                     |
| -------------------------------- | -------------------------------- | -------------------------------- |
| apierrors.OrderHistoryBadRequest | 400                              | application/json                 |
| apierrors.Unauthorized           | 401                              | application/json                 |
| apierrors.Forbidden              | 403                              | application/json                 |
| apierrors.NotFound               | 404                              | application/json                 |
| apierrors.InternalServerError    | 500                              | application/json                 |
| apierrors.APIError               | 4XX, 5XX                         | \*/\*                            |

## PlaceAdvancedOrder

Place an OCO, OTO, OTOCO or bracket order in one request. `type` selects the shape of `payload`.

- `OCO`: two sibling orders; the first fill on either cancels the other.
- `OTO`: a parent and one child; the child is released when the parent fills completely.
- `OTOCO`: a parent and two or three children, released together as an OCO group when the parent fills.
- `BRACKET`: an entry with a profit target and a stop loss, released when the entry fills; a fill on either cancels the other.

Every order is specified in full. Relationships between orders (opposite sides, matching symbols, child quantities against the parent's) are **not** validated: you are responsible for making the children close the position the parent opens.

Option orders accept only `DAY` and `GTC` for `timeInForce`.

### Example Usage: bracket

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="bracket" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeBracket,
        Payload: components.CreatePayloadBracketPayload(
            components.BracketPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Entry: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceDay,
                },
                ProfitTarget: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSell,
                    Type: components.AdvancedOrderTypeLimit,
                    Qty: "100",
                    Price: financedev.Pointer("165.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceGtc,
                },
                StopLoss: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSell,
                    Type: components.AdvancedOrderTypeStop,
                    Qty: "100",
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceGtc,
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="flat" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeBracket,
        Payload: components.CreatePayloadBracketPayload(
            components.BracketPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Entry: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuyToCover,
                    Type: components.AdvancedOrderTypeStop,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExtendedHours,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                ProfitTarget: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExt,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                StopLoss: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSellShort,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceAtTheClose,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="flat_message" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeBracket,
        Payload: components.CreatePayloadBracketPayload(
            components.BracketPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Entry: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuyToCover,
                    Type: components.AdvancedOrderTypeStop,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExtendedHours,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                ProfitTarget: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExt,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                StopLoss: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSellShort,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceAtTheClose,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="flat_string" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeBracket,
        Payload: components.CreatePayloadBracketPayload(
            components.BracketPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Entry: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuyToCover,
                    Type: components.AdvancedOrderTypeStop,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExtendedHours,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                ProfitTarget: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExt,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                StopLoss: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSellShort,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceAtTheClose,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="flat_with_codes" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeBracket,
        Payload: components.CreatePayloadBracketPayload(
            components.BracketPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Entry: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuyToCover,
                    Type: components.AdvancedOrderTypeStop,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExtendedHours,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                ProfitTarget: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExt,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                StopLoss: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSellShort,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceAtTheClose,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="nested" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeBracket,
        Payload: components.CreatePayloadBracketPayload(
            components.BracketPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Entry: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuyToCover,
                    Type: components.AdvancedOrderTypeStop,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExtendedHours,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                ProfitTarget: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExt,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                StopLoss: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSellShort,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceAtTheClose,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_bad_request

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="nested_bad_request" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeBracket,
        Payload: components.CreatePayloadBracketPayload(
            components.BracketPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Entry: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuyToCover,
                    Type: components.AdvancedOrderTypeStop,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExtendedHours,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                ProfitTarget: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExt,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                StopLoss: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSellShort,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceAtTheClose,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="nested_error_object" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeBracket,
        Payload: components.CreatePayloadBracketPayload(
            components.BracketPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Entry: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuyToCover,
                    Type: components.AdvancedOrderTypeStop,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExtendedHours,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                ProfitTarget: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExt,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                StopLoss: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSellShort,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceAtTheClose,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_shared_http_error

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="nested_shared_http_error" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeBracket,
        Payload: components.CreatePayloadBracketPayload(
            components.BracketPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Entry: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuyToCover,
                    Type: components.AdvancedOrderTypeStop,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExtendedHours,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                ProfitTarget: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceExt,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
                StopLoss: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideSellShort,
                    Type: components.AdvancedOrderTypeStopLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    StopPrice: financedev.Pointer("140.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceAtTheClose,
                    StrikePrice: financedev.Pointer("150.00"),
                    Maturity: financedev.Pointer("2026-12-18"),
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: oco

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="oco" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeOco,
        Payload: components.CreatePayloadOCOPayload(
            components.OCOPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Orders: []components.AdvancedOrder{
                    components.AdvancedOrder{
                        Symbol: "AAPL",
                        Side: components.AdvancedOrderSideSell,
                        Type: components.AdvancedOrderTypeLimit,
                        Qty: "100",
                        Price: financedev.Pointer("165.00"),
                        TimeInForce: components.AdvancedOrderTimeInForceGtc,
                    },
                    components.AdvancedOrder{
                        Symbol: "AAPL",
                        Side: components.AdvancedOrderSideSell,
                        Type: components.AdvancedOrderTypeStop,
                        Qty: "100",
                        StopPrice: financedev.Pointer("140.00"),
                        TimeInForce: components.AdvancedOrderTimeInForceGtc,
                    },
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: oto

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="oto" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeOto,
        Payload: components.CreatePayloadOTOPayload(
            components.OTOPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Parent: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceDay,
                },
                Children: []components.AdvancedOrder{
                    components.AdvancedOrder{
                        Symbol: "AAPL",
                        Side: components.AdvancedOrderSideSell,
                        Type: components.AdvancedOrderTypeLimit,
                        Qty: "100",
                        Price: financedev.Pointer("165.00"),
                        TimeInForce: components.AdvancedOrderTimeInForceGtc,
                    },
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```
### Example Usage: otoco

<!-- UsageSnippet language="go" operationID="placeAdvancedOrder" method="post" path="/v1/orders/advanced" example="otoco" -->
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

    res, err := s.Orders.PlaceAdvancedOrder(ctx, components.PlaceAdvancedOrdRequest{
        Type: components.PlaceAdvancedOrdRequestTypeOtoco,
        Payload: components.CreatePayloadOTOPayload(
            components.OTOPayload{
                TradingAccountID: financedev.Pointer("ACC123456"),
                Parent: components.AdvancedOrder{
                    Symbol: "AAPL",
                    Side: components.AdvancedOrderSideBuy,
                    Type: components.AdvancedOrderTypeLimit,
                    Qty: "100",
                    Price: financedev.Pointer("150.00"),
                    TimeInForce: components.AdvancedOrderTimeInForceDay,
                },
                Children: []components.AdvancedOrder{
                    components.AdvancedOrder{
                        Symbol: "AAPL",
                        Side: components.AdvancedOrderSideSell,
                        Type: components.AdvancedOrderTypeLimit,
                        Qty: "100",
                        Price: financedev.Pointer("165.00"),
                        TimeInForce: components.AdvancedOrderTimeInForceGtc,
                    },
                    components.AdvancedOrder{
                        Symbol: "AAPL",
                        Side: components.AdvancedOrderSideSell,
                        Type: components.AdvancedOrderTypeStop,
                        Qty: "100",
                        StopPrice: financedev.Pointer("140.00"),
                        TimeInForce: components.AdvancedOrderTimeInForceGtc,
                    },
                },
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.PlaceAdvancedOrdResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |
| `request`                                                                                | [components.PlaceAdvancedOrdRequest](../../models/components/placeadvancedordrequest.md) | :heavy_check_mark:                                                                       | The request object to use for the request.                                               |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.PlaceAdvancedOrderResponse](../../models/operations/placeadvancedorderresponse.md), error**

### Errors

| Error Type                            | Status Code                           | Content Type                          |
| ------------------------------------- | ------------------------------------- | ------------------------------------- |
| apierrors.BadRequest                  | 400                                   | application/json                      |
| apierrors.Unauthorized                | 401                                   | application/json                      |
| apierrors.Forbidden                   | 403                                   | application/json                      |
| apierrors.NotFound                    | 404                                   | application/json                      |
| apierrors.AuthenticationErrorEnvelope | 408                                   | application/json                      |
| apierrors.InternalServerError         | 500                                   | application/json                      |
| apierrors.AuthenticationErrorEnvelope | 503, 504                              | application/json                      |
| apierrors.APIError                    | 4XX, 5XX                              | \*/\*                                 |