# Users

## Overview

### Available Operations

* [GetInfo](#getinfo) - Get User Info

## GetInfo

Return only the authenticated user's numeric ID and current email address from the user record. Accepts the same Bearer access tokens as GET /v1/users/me and does not load application or onboarding data. Responses are not cached.

### Example Usage

<!-- UsageSnippet language="go" operationID="getUserInfo" method="get" path="/v1/users/info" -->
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

    res, err := s.Users.GetInfo(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.UserInfoResponse != nil {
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

**[*operations.GetUserInfoResponse](../../models/operations/getuserinforesponse.md), error**

### Errors

| Error Type          | Status Code         | Content Type        |
| ------------------- | ------------------- | ------------------- |
| apierrors.Forbidden | 403                 | application/json    |
| apierrors.APIError  | 4XX, 5XX            | \*/\*               |