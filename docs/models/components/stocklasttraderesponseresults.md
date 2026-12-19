# StockLastTradeResponseResults

Last trade object


## Fields

| Field                                                             | Type                                                              | Required                                                          | Description                                                       |
| ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- |
| `Conditions`                                                      | []`int64`                                                         | :heavy_minus_sign:                                                | Trade conditions                                                  |
| `Correction`                                                      | `*int64`                                                          | :heavy_minus_sign:                                                | Correction indicator                                              |
| `Exchange`                                                        | `*int64`                                                          | :heavy_minus_sign:                                                | Numeric exchange identifier supplied by the market data provider. |
| `ID`                                                              | `*string`                                                         | :heavy_minus_sign:                                                | Trade ID                                                          |
| `ParticipantTimestamp`                                            | `*int64`                                                          | :heavy_minus_sign:                                                | Participant timestamp                                             |
| `Price`                                                           | `*float64`                                                        | :heavy_minus_sign:                                                | Trade price                                                       |
| `SequenceNumber`                                                  | `*int64`                                                          | :heavy_minus_sign:                                                | Sequence number                                                   |
| `SipTimestamp`                                                    | `*int64`                                                          | :heavy_minus_sign:                                                | SIP timestamp                                                     |
| `Size`                                                            | `*float64`                                                        | :heavy_minus_sign:                                                | Trade size (shares)                                               |
| `Tape`                                                            | `*int64`                                                          | :heavy_minus_sign:                                                | Tape                                                              |
| `Ticker`                                                          | `*string`                                                         | :heavy_minus_sign:                                                | Ticker symbol                                                     |
| `TrfID`                                                           | `*int64`                                                          | :heavy_minus_sign:                                                | TRF ID                                                            |
| `TrfTimestamp`                                                    | `*int64`                                                          | :heavy_minus_sign:                                                | TRF timestamp                                                     |