# GetInsiderTransactionsRequest


## Fields

| Field                                                                          | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `Symbol`                                                                       | `string`                                                                       | :heavy_check_mark:                                                             | Stock symbol, such as AAPL. Use it to narrow results to one company.           |
| `From`                                                                         | [*types.Date](../../types/date.md)                                             | :heavy_minus_sign:                                                             | Optional start date in YYYY-MM-DD format. Use it to begin the research window. |
| `To`                                                                           | [*types.Date](../../types/date.md)                                             | :heavy_minus_sign:                                                             | Optional end date in YYYY-MM-DD format. Use it to end the research window.     |