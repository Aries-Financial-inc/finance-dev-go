# TenderOffersResponse

Tender offers found for the requested security and date window.


## Fields

| Field                                                                                               | Type                                                                                                | Required                                                                                            | Description                                                                                         |
| --------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `Security`                                                                                          | [*components.TenderOffersResponseSecurity](../../models/components/tenderoffersresponsesecurity.md) | :heavy_minus_sign:                                                                                  | Security the tender offers relate to                                                                |
| `TenderOffers`                                                                                      | [][components.TenderOffer](../../models/components/tenderoffer.md)                                  | :heavy_check_mark:                                                                                  | List of tender offer records                                                                        |