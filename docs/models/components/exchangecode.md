# ExchangeCode

Two-to-three-letter exchange code identifying a global stock exchange (e.g. `US` = U.S. exchanges, `L` = London, `HK` = Hong Kong, `T` = Tokyo, `PA` = Paris). Used as the `exchange` query parameter for market-status and market-holiday endpoints. Other endpoints may return a different exchange-code format depending on the upstream data source.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.ExchangeCodeAd

// Open enum: custom values can be created with a direct type cast
custom := components.ExchangeCode("custom_value")
```


## Values

| Name              | Value             |
| ----------------- | ----------------- |
| `ExchangeCodeAd`  | AD                |
| `ExchangeCodeAs`  | AS                |
| `ExchangeCodeAt`  | AT                |
| `ExchangeCodeAx`  | AX                |
| `ExchangeCodeBa`  | BA                |
| `ExchangeCodeBc`  | BC                |
| `ExchangeCodeBd`  | BD                |
| `ExchangeCodeBe`  | BE                |
| `ExchangeCodeBh`  | BH                |
| `ExchangeCodeBk`  | BK                |
| `ExchangeCodeBo`  | BO                |
| `ExchangeCodeBr`  | BR                |
| `ExchangeCodeCa`  | CA                |
| `ExchangeCodeCn`  | CN                |
| `ExchangeCodeCo`  | CO                |
| `ExchangeCodeCr`  | CR                |
| `ExchangeCodeCs`  | CS                |
| `ExchangeCodeDb`  | DB                |
| `ExchangeCodeDe`  | DE                |
| `ExchangeCodeDu`  | DU                |
| `ExchangeCodeF`   | F                 |
| `ExchangeCodeHa`  | HA                |
| `ExchangeCodeHe`  | HE                |
| `ExchangeCodeHk`  | HK                |
| `ExchangeCodeHm`  | HM                |
| `ExchangeCodeIc`  | IC                |
| `ExchangeCodeIr`  | IR                |
| `ExchangeCodeIs`  | IS                |
| `ExchangeCodeJk`  | JK                |
| `ExchangeCodeJo`  | JO                |
| `ExchangeCodeKl`  | KL                |
| `ExchangeCodeKq`  | KQ                |
| `ExchangeCodeKs`  | KS                |
| `ExchangeCodeKw`  | KW                |
| `ExchangeCodeL`   | L                 |
| `ExchangeCodeLs`  | LS                |
| `ExchangeCodeMc`  | MC                |
| `ExchangeCodeMe`  | ME                |
| `ExchangeCodeMi`  | MI                |
| `ExchangeCodeMt`  | MT                |
| `ExchangeCodeMu`  | MU                |
| `ExchangeCodeMx`  | MX                |
| `ExchangeCodeNe`  | NE                |
| `ExchangeCodeNl`  | NL                |
| `ExchangeCodeNs`  | NS                |
| `ExchangeCodeNz`  | NZ                |
| `ExchangeCodeOl`  | OL                |
| `ExchangeCodeOm`  | OM                |
| `ExchangeCodePa`  | PA                |
| `ExchangeCodePk`  | PK                |
| `ExchangeCodePm`  | PM                |
| `ExchangeCodePr`  | PR                |
| `ExchangeCodeQa`  | QA                |
| `ExchangeCodeRg`  | RG                |
| `ExchangeCodeRo`  | RO                |
| `ExchangeCodeSa`  | SA                |
| `ExchangeCodeSc`  | SC                |
| `ExchangeCodeSg`  | SG                |
| `ExchangeCodeSi`  | SI                |
| `ExchangeCodeSn`  | SN                |
| `ExchangeCodeSr`  | SR                |
| `ExchangeCodeSs`  | SS                |
| `ExchangeCodeSt`  | ST                |
| `ExchangeCodeSw`  | SW                |
| `ExchangeCodeSx`  | SX                |
| `ExchangeCodeSz`  | SZ                |
| `ExchangeCodeT`   | T                 |
| `ExchangeCodeTa`  | TA                |
| `ExchangeCodeTg`  | TG                |
| `ExchangeCodeTl`  | TL                |
| `ExchangeCodeTo`  | TO                |
| `ExchangeCodeTw`  | TW                |
| `ExchangeCodeTwo` | TWO               |
| `ExchangeCodeUs`  | US                |
| `ExchangeCodeV`   | V                 |
| `ExchangeCodeVi`  | VI                |
| `ExchangeCodeVn`  | VN                |
| `ExchangeCodeVs`  | VS                |
| `ExchangeCodeWa`  | WA                |