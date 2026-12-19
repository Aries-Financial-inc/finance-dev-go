# OptionTradesResponseResult


## Fields

| Field                                                             | Type                                                              | Required                                                          | Description                                                       |
| ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- |
| `Conditions`                                                      | []`int64`                                                         | :heavy_minus_sign:                                                | Trade conditions                                                  |
| `Correction`                                                      | `*int64`                                                          | :heavy_minus_sign:                                                | Correction indicator                                              |
| `Exchange`                                                        | `*int64`                                                          | :heavy_minus_sign:                                                | Numeric exchange identifier supplied by the market data provider. |
| `ParticipantTimestamp`                                            | `*int64`                                                          | :heavy_minus_sign:                                                | Participant timestamp (nanoseconds)                               |
| `Price`                                                           | `*float64`                                                        | :heavy_minus_sign:                                                | Trade price                                                       |
| `SipTimestamp`                                                    | `*int64`                                                          | :heavy_minus_sign:                                                | SIP timestamp (nanoseconds)                                       |
| `Size`                                                            | `*float64`                                                        | :heavy_minus_sign:                                                | Trade size (contracts)                                            |