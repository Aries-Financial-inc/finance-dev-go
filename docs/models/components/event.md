# Event


## Fields

| Field                                                          | Type                                                           | Required                                                       | Description                                                    |
| -------------------------------------------------------------- | -------------------------------------------------------------- | -------------------------------------------------------------- | -------------------------------------------------------------- |
| `Event`                                                        | `*string`                                                      | :heavy_minus_sign:                                             | Title of the earnings call event.                              |
| `LiveAudio`                                                    | `*string`                                                      | :heavy_minus_sign:                                             | URL of the live audio stream for the call.                     |
| `Quarter`                                                      | `*int64`                                                       | :heavy_minus_sign:                                             | Fiscal quarter of the earnings call.                           |
| `Recording`                                                    | `*string`                                                      | :heavy_minus_sign:                                             | URL of the recorded audio of the call.                         |
| `Symbol`                                                       | `*string`                                                      | :heavy_minus_sign:                                             | Ticker symbol of the company.                                  |
| `Time`                                                         | `*string`                                                      | :heavy_minus_sign:                                             | Timestamp of the earnings call as provided by the data vendor. |
| `Year`                                                         | `*int64`                                                       | :heavy_minus_sign:                                             | Fiscal year of the earnings call.                              |