# SocialSentimentResponseData


## Fields

| Field                                                       | Type                                                        | Required                                                    | Description                                                 |
| ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- |
| `AtTime`                                                    | `*string`                                                   | :heavy_minus_sign:                                          | Timestamp of the data point as provided by the data vendor. |
| `Mention`                                                   | `*int64`                                                    | :heavy_minus_sign:                                          | Total number of mentions.                                   |
| `NegativeMention`                                           | `*int64`                                                    | :heavy_minus_sign:                                          | Number of negative mentions.                                |
| `NegativeScore`                                             | `*float64`                                                  | :heavy_minus_sign:                                          | Negative sentiment score.                                   |
| `PositiveMention`                                           | `*int64`                                                    | :heavy_minus_sign:                                          | Number of positive mentions.                                |
| `PositiveScore`                                             | `*float64`                                                  | :heavy_minus_sign:                                          | Positive sentiment score.                                   |
| `Score`                                                     | `*float64`                                                  | :heavy_minus_sign:                                          | Overall sentiment score.                                    |