# WatchlistResponse

Response body containing the user's saved watchlists.


## Fields

| Field                                                                                                      | Type                                                                                                       | Required                                                                                                   | Description                                                                                                |
| ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `UserID`                                                                                                   | `*int64`                                                                                                   | :heavy_minus_sign:                                                                                         | User ID that owns these watchlists. Use it to confirm the response belongs to the expected connected user. |
| `Watchlist`                                                                                                | [][components.Watchlist](../../models/components/watchlist.md)                                             | :heavy_minus_sign:                                                                                         | Saved watchlists for the user. Render each item as a named list of symbols.                                |