# GetUnifiedSnapshotType

Asset class filter for unified snapshot.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
)

value := operations.GetUnifiedSnapshotTypeStocks

// Open enum: custom values can be created with a direct type cast
custom := operations.GetUnifiedSnapshotType("custom_value")
```


## Values

| Name                            | Value                           |
| ------------------------------- | ------------------------------- |
| `GetUnifiedSnapshotTypeStocks`  | stocks                          |
| `GetUnifiedSnapshotTypeOptions` | options                         |
| `GetUnifiedSnapshotTypeFx`      | fx                              |
| `GetUnifiedSnapshotTypeCrypto`  | crypto                          |
| `GetUnifiedSnapshotTypeIndices` | indices                         |