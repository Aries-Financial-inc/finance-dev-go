# PredMdElectionNational

The chamber-control markets. A market the venue does not list for the cycle is `null`.


## Fields

| Field                                                                                   | Type                                                                                    | Required                                                                                | Description                                                                             |
| --------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| `BalanceOfPower`                                                                        | [*components.BalanceOfPower](../../models/components/balanceofpower.md)                 | :heavy_check_mark:                                                                      | Which party controls each chamber: one outcome per Senate × House split (`FEDRO_1126`). |
| `HouseControl`                                                                          | [*components.HouseControl](../../models/components/housecontrol.md)                     | :heavy_check_mark:                                                                      | Which party controls the House (`HORC_1126`).                                           |
| `SenateControl`                                                                         | [*components.SenateControl](../../models/components/senatecontrol.md)                   | :heavy_check_mark:                                                                      | Which party holds the Senate majority (`SENM_1126`).                                    |