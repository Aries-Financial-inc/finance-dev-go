# NewsTypeEnum

Source category of the news item. Pick one:
- `news` — Editorial news articles from journalists and news services.
- `press_release` — Official press releases issued directly by companies.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.NewsTypeEnumNews

// Open enum: custom values can be created with a direct type cast
custom := components.NewsTypeEnum("custom_value")
```


## Values

| Name                       | Value                      |
| -------------------------- | -------------------------- |
| `NewsTypeEnumNews`         | news                       |
| `NewsTypeEnumPressRelease` | press_release              |