# Data sources are grouped per provider, resources split per type

`pigeonhole_resource_file` checks `data` blocks by default, but unlike resources (one file per pluralized type, e.g. `azurerm_key_vaults.tf`) all data sources of a provider share one file, `data_<provider name>.tf` (e.g. `data_azurerm.tf`). Data sources are typically few, read-only lookups, so per-type files would scatter a handful of small blocks across many files. The provider name is the type prefix before the first `_`; provider aliases and the `provider` meta-argument are deliberately ignored so the filename stays predictable from the type alone.

## Considered Options

- **Data not checked by default** (the original in-house convention): rejected in favour of covering data out of the box.
- **Per-type data files** (`data_<type>.tf`): still reachable via `data_format`, but not the default.
- **Splitting by provider alias**: rejected as harder to predict.

## Consequences

Changing this default later would move files for every user who relies on it. Configs that want the original convention (resources only) must set `blocks = ["resource"]`.
