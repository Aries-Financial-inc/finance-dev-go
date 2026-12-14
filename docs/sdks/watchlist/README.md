# Watchlist

## Overview

### Available Operations

* [List](#list) - List Watchlists
* [Create](#create) - Create Watchlist
* [ReplaceAll](#replaceall) - Replace All Watchlists
* [Delete](#delete) - Delete Watchlist
* [Get](#get) - Get Watchlist
* [UpdateWatchlist](#updatewatchlist) - Update Watchlist

## List

List all watchlists owned by the authenticated user. Users normally always have at least one watchlist; if the user has none, this endpoint returns 500 rather than an empty list.

### Example Usage

<!-- UsageSnippet language="go" operationID="getConfigWatchlists" method="get" path="/v1/config/watchlist" example="watchlists" -->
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

    res, err := s.Watchlist.List(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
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

**[*operations.GetConfigWatchlistsResponse](../../models/operations/getconfigwatchlistsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## Create

Create a new watchlist for the authenticated user. Watchlist names must be unique per user; creating a watchlist with a name the user already has returns 400 with error code `WATCHLIST_ALREADY_EXISTS`.

**Symbol validation:** Submitted symbols are uppercased, de-duplicated, and checked against the symbol resolver. Symbols that can't be resolved are dropped from the stored list and returned in the response's `invalid_symbols` field instead of causing the request to fail.

### Example Usage: createWatchlist

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="createWatchlist" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "Tech Stocks",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: created

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="created" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: createdWithInvalidSymbols

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="createdWithInvalidSymbols" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: flat

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="flat" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="flat_message" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="flat_string" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="flat_with_codes" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="nested" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: nested_bad_request

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="nested_bad_request" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="nested_error_object" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: nested_shared_http_error

<!-- UsageSnippet language="go" operationID="createConfigWatchlist" method="post" path="/v1/config/watchlist" example="nested_shared_http_error" -->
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

    res, err := s.Watchlist.Create(ctx, components.CreateWatchlistRequest{
        Name: "<value>",
        Symbols: []string{
            "AAPL",
            "GOOGL",
            "MSFT",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                              | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `ctx`                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                  | :heavy_check_mark:                                                                     | The context to use for the request.                                                    |
| `request`                                                                              | [components.CreateWatchlistRequest](../../models/components/createwatchlistrequest.md) | :heavy_check_mark:                                                                     | The request object to use for the request.                                             |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.CreateConfigWatchlistResponse](../../models/operations/createconfigwatchlistresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## ReplaceAll

Replace the authenticated user's entire set of watchlists in a single call. Send the full desired list as an array: entries matching an existing watchlist by `name` (exact, case-sensitive) are updated in place, keeping their `id` and replacing their `symbols`; entries with a new `name` are created; and every existing watchlist whose `name` is **not** present in the array is deleted. Sending an empty array `[]` deletes all of the user's watchlists and creates a single new `"Default"` watchlist with no symbols.

Unlike Create and Update, symbols sent here are stored as-is and are **not** uppercased or checked against the symbol resolver. If `symbols` is omitted for an entry, that watchlist is stored with `symbols: null`.

### Example Usage: flat

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="flat" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="flat_message" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{
        components.WatchlistRequest{
            Name: "<value>",
            Symbols: []string{
                "AAPL",
                "GOOGL",
                "MSFT",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="flat_string" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{
        components.WatchlistRequest{
            Name: "<value>",
            Symbols: []string{
                "AAPL",
                "GOOGL",
                "MSFT",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="flat_with_codes" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{
        components.WatchlistRequest{
            Name: "<value>",
            Symbols: []string{
                "AAPL",
                "GOOGL",
                "MSFT",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="nested" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_bad_request

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="nested_bad_request" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="nested_error_object" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_shared_http_error

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="nested_shared_http_error" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: replaceAll

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="replaceAll" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{
        components.WatchlistRequest{
            Name: "Tech Stocks",
            Symbols: []string{
                "AAPL",
                "GOOGL",
                "MSFT",
            },
        },
        components.WatchlistRequest{
            Name: "Finance",
            Symbols: []string{
                "JPM",
                "BAC",
                "GS",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: replaced

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="replaced" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: resetAll

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="resetAll" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```
### Example Usage: resetToDefault

<!-- UsageSnippet language="go" operationID="replaceConfigWatchlists" method="put" path="/v1/config/watchlist" example="resetToDefault" -->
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

    res, err := s.Watchlist.ReplaceAll(ctx, []components.WatchlistRequest{
        components.WatchlistRequest{
            Name: "<value>",
            Symbols: []string{
                "AAPL",
                "GOOGL",
                "MSFT",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.WatchlistResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `request`                                                | [[]components.WatchlistRequest](../../.md)               | :heavy_check_mark:                                       | The request object to use for the request.               |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.ReplaceConfigWatchlistsResponse](../../models/operations/replaceconfigwatchlistsresponse.md), error**

### Errors

| Error Type             | Status Code            | Content Type           |
| ---------------------- | ---------------------- | ---------------------- |
| apierrors.BadRequest   | 400                    | application/json       |
| apierrors.Unauthorized | 401                    | application/json       |
| apierrors.Forbidden    | 403                    | application/json       |
| apierrors.APIError     | 4XX, 5XX               | \*/\*                  |

## Delete

Delete one of the user's watchlists by its numeric ID.

**Important — last-watchlist rule:** If this is the user's *only remaining* watchlist, the server does not actually delete it. Instead it **resets it to a default empty state** (name set to `"Default"`, `symbols` cleared) so the user always has at least one watchlist available in the UI.

**Tip:** The response body returns the affected watchlist — whether it was actually deleted or reset — so you can update your local store without making a follow-up GET request. Compare `name` and `symbols` in the response to decide whether to render the 'reset to default' state.

### Example Usage: deleted

<!-- UsageSnippet language="go" operationID="deleteConfigWatchlistById" method="delete" path="/v1/config/watchlist/{watchlist_id}" example="deleted" -->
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

    res, err := s.Watchlist.Delete(ctx, 12345)
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: resetToDefault

<!-- UsageSnippet language="go" operationID="deleteConfigWatchlistById" method="delete" path="/v1/config/watchlist/{watchlist_id}" example="resetToDefault" -->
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

    res, err := s.Watchlist.Delete(ctx, 12345)
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                           | Type                                                                                                                                                | Required                                                                                                                                            | Description                                                                                                                                         | Example                                                                                                                                             |
| --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                               | [context.Context](https://pkg.go.dev/context#Context)                                                                                               | :heavy_check_mark:                                                                                                                                  | The context to use for the request.                                                                                                                 |                                                                                                                                                     |
| `watchlistID`                                                                                                                                       | `int64`                                                                                                                                             | :heavy_check_mark:                                                                                                                                  | The numeric ID of the watchlist to delete. You can get this from a previous list/create/update response (the `id` field in the returned watchlist). | 12345                                                                                                                                               |
| `opts`                                                                                                                                              | [][operations.Option](../../models/operations/option.md)                                                                                            | :heavy_minus_sign:                                                                                                                                  | The options for this request.                                                                                                                       |                                                                                                                                                     |

### Response

**[*operations.DeleteConfigWatchlistByIDResponse](../../models/operations/deleteconfigwatchlistbyidresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## Get

Retrieve a single watchlist owned by the authenticated user, identified by its numeric `watchlist_id`.

### Example Usage

<!-- UsageSnippet language="go" operationID="getConfigWatchlistById" method="get" path="/v1/config/watchlist/{watchlist_id}" example="found" -->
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

    res, err := s.Watchlist.Get(ctx, 12345)
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                             | Type                                                                                                                                                  | Required                                                                                                                                              | Description                                                                                                                                           | Example                                                                                                                                               |
| ----------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                 | [context.Context](https://pkg.go.dev/context#Context)                                                                                                 | :heavy_check_mark:                                                                                                                                    | The context to use for the request.                                                                                                                   |                                                                                                                                                       |
| `watchlistID`                                                                                                                                         | `int64`                                                                                                                                               | :heavy_check_mark:                                                                                                                                    | The numeric ID of the watchlist to retrieve. You can get this from a previous list/create/update response (the `id` field in the returned watchlist). | 12345                                                                                                                                                 |
| `opts`                                                                                                                                                | [][operations.Option](../../models/operations/option.md)                                                                                              | :heavy_minus_sign:                                                                                                                                    | The options for this request.                                                                                                                         |                                                                                                                                                       |

### Response

**[*operations.GetConfigWatchlistByIDResponse](../../models/operations/getconfigwatchlistbyidresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## UpdateWatchlist

Partially update a watchlist owned by the authenticated user: rename it, add symbols, remove symbols, or any combination of these. Include at least one of `name`, `add_symbols`, or `remove_symbols`. Renaming to a name the user already uses for another watchlist returns 400 with error code `WATCHLIST_ALREADY_EXISTS`.

**Symbol validation:** Symbols in `add_symbols` are uppercased; symbols already in the watchlist are skipped, and the rest are checked against the symbol resolver. Any that can't be resolved are dropped from the stored list and returned in the response's `invalid_symbols` field. Symbols in `remove_symbols` are uppercased for comparison and removed from the resulting symbol set after additions are applied, so a symbol present in both lists ends up removed.

### Example Usage: addAndRemoveSymbols

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="addAndRemoveSymbols" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(
        components.UpdateWatchlistRequest2{
            AddSymbols: []string{
                "TSLA",
            },
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: flat

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="flat" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest1(
        components.UpdateWatchlistRequest1{
            AddSymbols: []string{
                "TSLA",
            },
            Name: "<value>",
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="flat_message" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(
        components.UpdateWatchlistRequest2{
            AddSymbols: []string{
                "TSLA",
            },
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="flat_string" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(
        components.UpdateWatchlistRequest2{
            AddSymbols: []string{
                "TSLA",
            },
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="flat_with_codes" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(
        components.UpdateWatchlistRequest2{
            AddSymbols: []string{
                "TSLA",
            },
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="nested" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(
        components.UpdateWatchlistRequest2{
            AddSymbols: []string{
                "TSLA",
            },
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: nested_bad_request

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="nested_bad_request" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest1(
        components.UpdateWatchlistRequest1{
            AddSymbols: []string{
                "TSLA",
            },
            Name: "<value>",
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="nested_error_object" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(
        components.UpdateWatchlistRequest2{
            AddSymbols: []string{
                "TSLA",
            },
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: nested_shared_http_error

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="nested_shared_http_error" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest1(
        components.UpdateWatchlistRequest1{
            AddSymbols: []string{
                "TSLA",
            },
            Name: "<value>",
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: renameWatchlist

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="renameWatchlist" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest1(
        components.UpdateWatchlistRequest1{
            Name: "Growth Stocks",
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: renamed

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="renamed" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(
        components.UpdateWatchlistRequest2{
            AddSymbols: []string{
                "TSLA",
            },
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: symbolsUpdated

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="symbolsUpdated" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(
        components.UpdateWatchlistRequest2{
            AddSymbols: []string{
                "TSLA",
            },
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```
### Example Usage: symbolsUpdatedWithInvalid

<!-- UsageSnippet language="go" operationID="updateConfigWatchlistById" method="patch" path="/v1/config/watchlist/{watchlist_id}" example="symbolsUpdatedWithInvalid" -->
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

    res, err := s.Watchlist.UpdateWatchlist(ctx, 12345, components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(
        components.UpdateWatchlistRequest2{
            AddSymbols: []string{
                "TSLA",
            },
            RemoveSymbols: []string{
                "MSFT",
            },
        },
    ))
    if err != nil {
        log.Fatal(err)
    }
    if res.Watchlist != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                           | Type                                                                                                                                                | Required                                                                                                                                            | Description                                                                                                                                         | Example                                                                                                                                             |
| --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                               | [context.Context](https://pkg.go.dev/context#Context)                                                                                               | :heavy_check_mark:                                                                                                                                  | The context to use for the request.                                                                                                                 |                                                                                                                                                     |
| `watchlistID`                                                                                                                                       | `int64`                                                                                                                                             | :heavy_check_mark:                                                                                                                                  | The numeric ID of the watchlist to update. You can get this from a previous list/create/update response (the `id` field in the returned watchlist). | 12345                                                                                                                                               |
| `body`                                                                                                                                              | [components.UpdateWatchlistRequestUnion](../../models/components/updatewatchlistrequestunion.md)                                                    | :heavy_check_mark:                                                                                                                                  | At least one of `name`, `add_symbols`, or `remove_symbols` must be included.                                                                        |                                                                                                                                                     |
| `opts`                                                                                                                                              | [][operations.Option](../../models/operations/option.md)                                                                                            | :heavy_minus_sign:                                                                                                                                  | The options for this request.                                                                                                                       |                                                                                                                                                     |

### Response

**[*operations.UpdateConfigWatchlistByIDResponse](../../models/operations/updateconfigwatchlistbyidresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |