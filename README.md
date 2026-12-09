# eco-finance-command-center

A command-line portfolio operations utility that reconciles position totals reported by a portfolio book with a synthetic custody snapshot.

## What it does

`commandcenter.Reconcile` validates every position row, groups by portfolio and currency, totals book and custody amounts in integer minor units, reports the signed difference and matched/exception counts, and returns groups in stable order. Duplicate portfolio/currency/position keys, invalid currencies, negative amounts, and aggregate overflow are rejected before a result is returned.

The demo contains explicitly synthetic sample positions. This project does not place trades, connect to custodians, store payment credentials, or provide investment or credit advice.

## Run and validate

```powershell
go run ./cmd/demo
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

See [architecture](docs/architecture.md) and the [project overview](docs/index.html).
