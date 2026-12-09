# Retail operations architecture

The `internal/commandcenter` package turns caller-supplied operational snapshots into a deterministic action queue. Its inputs are store/SKU stock positions, fulfillment orders, shift coverage, and an explicit evaluation time. It validates record identity and numeric invariants before deriving replenishment, late-order, and staffing actions.

Priority order is critical (out of stock), high (low stock or overdue open order), then medium (staffing gap). Ties are resolved by store, reference, and action kind so the same snapshot always produces the same output. The package is pure in-memory logic: it has no database, network client, clock lookup, or persistent side effect.

`cmd/demo` supplies illustrative synthetic data to show the package contract. It is not a live retail feed or operational recommendation service. `docs/index.html` is a static overview and the Pages workflow uploads only the `docs/` directory.
