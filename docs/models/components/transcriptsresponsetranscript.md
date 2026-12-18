# TranscriptsResponseTranscript


## Fields

| Field                                                          | Type                                                           | Required                                                       | Description                                                    |
| -------------------------------------------------------------- | -------------------------------------------------------------- | -------------------------------------------------------------- | -------------------------------------------------------------- |
| `ID`                                                           | `*string`                                                      | :heavy_minus_sign:                                             | Transcript identifier, used to fetch the full transcript.      |
| `Quarter`                                                      | `*int64`                                                       | :heavy_minus_sign:                                             | Fiscal quarter of the earnings call.                           |
| `Time`                                                         | `*string`                                                      | :heavy_minus_sign:                                             | Timestamp of the earnings call as provided by the data vendor. |
| `Title`                                                        | `*string`                                                      | :heavy_minus_sign:                                             | Title of the earnings call transcript.                         |
| `Year`                                                         | `*int64`                                                       | :heavy_minus_sign:                                             | Fiscal year of the earnings call.                              |