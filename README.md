# eco-retail-command-center

A deterministic, offline operations board for surfacing store replenishment, overdue fulfillment, and staffing-coverage actions.

## What it does

`BuildActionQueue` validates a batch of store snapshots and produces an actionable queue:

- Flags zero-on-hand SKUs as critical and other at/below-reorder items as high priority.
- Suggests units needed to bring each item to its target stock.
- Escalates overdue open fulfillment orders, while ignoring fulfilled/cancelled orders.
- Identifies store shifts below required staffing and reports the coverage gap.
- Sorts all actions deterministically by priority, store, reference, and action kind.

Invalid timestamps, negative counts, inconsistent stock targets, duplicate records, and unknown order states fail validation rather than producing a misleading board.

## Run

```powershell
go run ./cmd/demo
```

The demo is intentionally self-contained and uses only synthetic store, stock, order, and shift data. It makes no network calls and does not connect to a point-of-sale, inventory, fulfillment, or staffing system.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Documentation

- [Architecture](docs/architecture.md)
- [Operations board overview](docs/index.html)

The Pages workflow publishes the static `docs/` directory; it does not configure repository Pages settings.
