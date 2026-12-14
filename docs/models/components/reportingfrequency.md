# ReportingFrequency

How often the underlying data is reported:
- `annual` — once per fiscal year (10-K, full-year statements).
- `quarterly` — once per fiscal quarter (10-Q, quarterly statements).

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.ReportingFrequencyAnnual

// Open enum: custom values can be created with a direct type cast
custom := components.ReportingFrequency("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `ReportingFrequencyAnnual`    | annual                        |
| `ReportingFrequencyQuarterly` | quarterly                     |