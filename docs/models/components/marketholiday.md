# MarketHoliday

Market holiday or special trading day.


## Fields

| Field                                                                                 | Type                                                                                  | Required                                                                              | Description                                                                           |
| ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `AtDate`                                                                              | [*types.Date](../../types/date.md)                                                    | :heavy_minus_sign:                                                                    | Date of the holiday in YYYY-MM-DD format                                              |
| `EventName`                                                                           | `*string`                                                                             | :heavy_minus_sign:                                                                    | Name of the holiday or special market event                                           |
| `TradingHour`                                                                         | `*string`                                                                             | :heavy_minus_sign:                                                                    | Trading hours for the day (e.g., 09:30-13:00 for early close, empty for full closure) |