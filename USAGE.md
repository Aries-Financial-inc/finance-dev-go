<!-- Start SDK Example Usage [usage] -->
```go
package main

import (
	"context"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	"log"
	"os"
)

func main() {
	ctx := context.Background()

	s := financedev.New(
		financedev.WithSecurity(components.Security{
			ClientID:     financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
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
<!-- End SDK Example Usage [usage] -->