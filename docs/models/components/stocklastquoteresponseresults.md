# StockLastQuoteResponseResults

Last NBBO quote object


## Fields

| Field                  | Type                   | Required               | Description            |
| ---------------------- | ---------------------- | ---------------------- | ---------------------- |
| `AskExchange`          | `*int64`               | :heavy_minus_sign:     | Ask exchange ID        |
| `AskPrice`             | `*float64`             | :heavy_minus_sign:     | Ask price              |
| `AskSize`              | `*int64`               | :heavy_minus_sign:     | Ask size               |
| `BidExchange`          | `*int64`               | :heavy_minus_sign:     | Bid exchange ID        |
| `BidPrice`             | `*float64`             | :heavy_minus_sign:     | Bid price              |
| `BidSize`              | `*int64`               | :heavy_minus_sign:     | Bid size               |
| `Conditions`           | []`int64`              | :heavy_minus_sign:     | Quote conditions       |
| `Indicators`           | []`int64`              | :heavy_minus_sign:     | Quote indicators       |
| `ParticipantTimestamp` | `*int64`               | :heavy_minus_sign:     | Participant timestamp  |
| `SequenceNumber`       | `*int64`               | :heavy_minus_sign:     | Sequence number        |
| `SipTimestamp`         | `*int64`               | :heavy_minus_sign:     | SIP timestamp          |
| `Tape`                 | `*int64`               | :heavy_minus_sign:     | Tape                   |
| `Ticker`               | `*string`              | :heavy_minus_sign:     | Ticker symbol          |
| `TrfTimestamp`         | `*int64`               | :heavy_minus_sign:     | TRF timestamp          |