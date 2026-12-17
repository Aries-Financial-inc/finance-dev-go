# GetNewsByIDRequest


## Fields

| Field                                                                    | Type                                                                     | Required                                                                 | Description                                                              | Example                                                                  |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ |
| `ID`                                                                     | `string`                                                                 | :heavy_check_mark:                                                       | Unique news item ID (must be numeric)                                    | 123456                                                                   |
| `NewsType`                                                               | [components.NewsTypeEnum](../../models/components/newstypeenum.md)       | :heavy_check_mark:                                                       | Type of news item to retrieve. Must be either 'news' or 'press_release'. | news                                                                     |