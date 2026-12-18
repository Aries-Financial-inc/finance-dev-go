# GetOptionOpenCloseRequest


## Fields

| Field                                                                          | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `Ticker`                                                                       | `string`                                                                       | :heavy_check_mark:                                                             | OCC option ticker symbol (e.g., O:AAPL251219C00150000)                         |
| `Date`                                                                         | [types.Date](../../types/date.md)                                              | :heavy_check_mark:                                                             | Date in YYYY-MM-DD format. Enter the specific calendar date you want to query. |