<!-- Start SDK Example Usage [usage] -->
```go
package main

import (
	"context"
	financedev "github.com/Aries-Financial-inc/finance-dev-go"
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
	"log"
)

func main() {
	ctx := context.Background()

	s := financedev.New(
		financedev.WithSecurity(components.Security{
			ClientID:     financedev.Pointer("<YOUR_CLIENT_ID_HERE>"),
			ClientSecret: financedev.Pointer("<YOUR_CLIENT_SECRET_HERE>"),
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