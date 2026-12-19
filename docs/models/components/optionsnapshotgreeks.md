# OptionSnapshotGreeks

Greeks when available (`OptionSnapshotGreeksDTO`).


## Fields

| Field                                        | Type                                         | Required                                     | Description                                  |
| -------------------------------------------- | -------------------------------------------- | -------------------------------------------- | -------------------------------------------- |
| `Delta`                                      | optionalnullable.OptionalNullable[`float64`] | :heavy_minus_sign:                           | Delta of the contract                        |
| `Gamma`                                      | optionalnullable.OptionalNullable[`float64`] | :heavy_minus_sign:                           | Gamma of the contract                        |
| `Theta`                                      | optionalnullable.OptionalNullable[`float64`] | :heavy_minus_sign:                           | Theta of the contract                        |
| `Vega`                                       | optionalnullable.OptionalNullable[`float64`] | :heavy_minus_sign:                           | Vega of the contract                         |