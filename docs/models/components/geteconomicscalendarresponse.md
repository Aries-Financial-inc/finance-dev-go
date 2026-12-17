# GetEconomicsCalendarResponse

Economic calendar response for the requested date. Use it to show macroeconomic events that may affect markets.


## Fields

| Field                                                                                    | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `Events`                                                                                 | [][components.EconomicsCalendarEvent](../../models/components/economicscalendarevent.md) | :heavy_minus_sign:                                                                       | List of economic calendar events for the requested date                                  |
| `ImportantDates`                                                                         | []`string`                                                                               | :heavy_minus_sign:                                                                       | Optional list of notable dates                                                           |