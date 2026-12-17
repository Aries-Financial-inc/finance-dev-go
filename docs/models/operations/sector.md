# Sector

Which industry sector to list tickers for. Use the exact uppercase value (including spaces) — these match the values returned by [GET /v1/equity/sector-wise-change](/api-reference/analytics/equity-sector-wise-change).
- `TECHNOLOGY` — software, hardware, semiconductors
- `HEALTHCARE` — pharma, biotech, medical devices, providers
- `FINANCIAL SERVICES` — banks, insurance, asset managers
- `CONSUMER CYCLICAL` — discretionary spending (autos, retail, travel)
- `CONSUMER DEFENSIVE` — staples (food, household goods, drugstores)
- `INDUSTRIALS` — manufacturing, transport, defense, machinery
- `ENERGY` — oil & gas, renewable energy
- `UTILITIES` — power, water, gas distribution
- `BASIC MATERIALS` — mining, chemicals, paper, metals
- `COMMUNICATION SERVICES` — telecom, media, internet platforms
- `REAL ESTATE` — REITs and real-estate operators
- `OTHER` — uncategorized
- `NONE` — no sector classification

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
)

value := operations.SectorHealthcare

// Open enum: custom values can be created with a direct type cast
custom := operations.Sector("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `SectorHealthcare`            | HEALTHCARE                    |
| `SectorUtilities`             | UTILITIES                     |
| `SectorConsumerCyclical`      | CONSUMER CYCLICAL             |
| `SectorIndustrials`           | INDUSTRIALS                   |
| `SectorConsumerDefensive`     | CONSUMER DEFENSIVE            |
| `SectorBasicMaterials`        | BASIC MATERIALS               |
| `SectorCommunicationServices` | COMMUNICATION SERVICES        |
| `SectorFinancialServices`     | FINANCIAL SERVICES            |
| `SectorTechnology`            | TECHNOLOGY                    |
| `SectorRealEstate`            | REAL ESTATE                   |
| `SectorNone`                  | NONE                          |
| `SectorOther`                 | OTHER                         |
| `SectorEnergy`                | ENERGY                        |