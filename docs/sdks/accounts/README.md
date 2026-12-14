# Accounts

## Overview

### Available Operations

* [GetPositions](#getpositions) - Get Account Positions
* [GetBalance](#getbalance) - Get Account Balance
* [Get](#get) - Get User Accounts

## GetPositions

Retrieve all open positions for a specific account. Use this for portfolio screens and pre-trade checks before selling or closing a position. Positions come only from the position-state MemoryDB read model; there is no Sterling or database fallback. An unavailable read model returns 503. Authorization accepts either the `account:information` or the `position:information` scope.

### Example Usage

<!-- UsageSnippet language="go" operationID="getAccountPositions" method="get" path="/v1/accounts/{id}/positions" -->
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

    res, err := s.Accounts.GetPositions(ctx, "TEST-ACCOUNT-001")
    if err != nil {
        log.Fatal(err)
    }
    if res.GetPositionsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                   | Type                                                                                                                        | Required                                                                                                                    | Description                                                                                                                 | Example                                                                                                                     |
| --------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                       | [context.Context](https://pkg.go.dev/context#Context)                                                                       | :heavy_check_mark:                                                                                                          | The context to use for the request.                                                                                         |                                                                                                                             |
| `id`                                                                                                                        | `string`                                                                                                                    | :heavy_check_mark:                                                                                                          | Account whose positions you want to read. Enter the account ID from [User Accounts](/api-reference/accounts/user-accounts). | TEST-ACCOUNT-001                                                                                                            |
| `opts`                                                                                                                      | [][operations.Option](../../models/operations/option.md)                                                                    | :heavy_minus_sign:                                                                                                          | The options for this request.                                                                                               |                                                                                                                             |

### Response

**[*operations.GetAccountPositionsResponse](../../models/operations/getaccountpositionsresponse.md), error**

### Errors

| Error Type                            | Status Code                           | Content Type                          |
| ------------------------------------- | ------------------------------------- | ------------------------------------- |
| apierrors.BadRequest                  | 400                                   | application/json                      |
| apierrors.Unauthorized                | 401                                   | application/json                      |
| apierrors.Forbidden                   | 403                                   | application/json                      |
| apierrors.NotFound                    | 404                                   | application/json                      |
| apierrors.InternalServerError         | 500                                   | application/json                      |
| apierrors.AuthenticationErrorEnvelope | 503                                   | application/json                      |
| apierrors.APIError                    | 4XX, 5XX                              | \*/\*                                 |

## GetBalance

Retrieve account balance, cash, equity, and buying power for a specific account (v2). Use this before showing an order ticket or checking whether the account can support a trade. Sterling and the stored balance are read concurrently. The stored read uses Dragonfly, then PostgreSQL on a full cache miss. Sterling supplies the balance when available, enriched with stored Apex fields; otherwise the stored balance is used.

### Example Usage: cashAccount

<!-- UsageSnippet language="go" operationID="getAccountBalance" method="get" path="/v2/accounts/{id}/balance" example="cashAccount" -->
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

    res, err := s.Accounts.GetBalance(ctx, "TEST-ACCOUNT-001")
    if err != nil {
        log.Fatal(err)
    }
    if res.AccountBalanceV2 != nil {
        // handle response
    }
}
```
### Example Usage: marginAccount

<!-- UsageSnippet language="go" operationID="getAccountBalance" method="get" path="/v2/accounts/{id}/balance" example="marginAccount" -->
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

    res, err := s.Accounts.GetBalance(ctx, "TEST-ACCOUNT-001")
    if err != nil {
        log.Fatal(err)
    }
    if res.AccountBalanceV2 != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    | Example                                                                                        |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |                                                                                                |
| `id`                                                                                           | `string`                                                                                       | :heavy_check_mark:                                                                             | Account whose balance you want to read. Enter the account ID from `GET /v1/users/me/accounts`. | TEST-ACCOUNT-001                                                                               |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |                                                                                                |

### Response

**[*operations.GetAccountBalanceResponse](../../models/operations/getaccountbalanceresponse.md), error**

### Errors

| Error Type                            | Status Code                           | Content Type                          |
| ------------------------------------- | ------------------------------------- | ------------------------------------- |
| apierrors.BadRequest                  | 400                                   | application/json                      |
| apierrors.Unauthorized                | 401                                   | application/json                      |
| apierrors.Forbidden                   | 403                                   | application/json                      |
| apierrors.NotFound                    | 404                                   | application/json                      |
| apierrors.InternalServerError         | 500                                   | application/json                      |
| apierrors.AuthenticationErrorEnvelope | 503                                   | application/json                      |
| apierrors.APIError                    | 4XX, 5XX                              | \*/\*                                 |

## Get

Retrieve all trading accounts for the currently authenticated user. Returns a list of accounts with trading account ID, broker account ID, status, simulation flag, and account type and class. Users may have multiple accounts (for example a live account and a simulation account). Requires bearer token authentication.

### Example Usage

<!-- UsageSnippet language="go" operationID="getUserAccounts" method="get" path="/v2/users/me/accounts" -->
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

    res, err := s.Accounts.Get(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.GetAccountsResponse != nil {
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

**[*operations.GetUserAccountsResponse](../../models/operations/getuseraccountsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |