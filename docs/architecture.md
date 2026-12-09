# Architecture

## Reconciliation core

`internal/commandcenter` is a pure Go package. `Reconcile` validates the complete input before returning, rejects duplicate `(portfolio, currency, position)` keys and negative minor-unit values, and uses checked `int64` aggregation. It groups by portfolio and currency, counts equal and discrepant position rows, and calculates `custody - book` without floating-point arithmetic.

## Determinism and boundaries

Groups are sorted by portfolio ID then currency. Struct-valued map keys avoid delimiter collisions. Currency conversion and valuation are deliberately outside the package: a comparison is meaningful only for matching supplied currency codes. The CLI uses synthetic snapshots. There are no trading, custody, payment, authentication, or advice integrations.

## Verification

Focused tests cover aggregation, signed differences, stable group ordering, empty input, duplicates, malformed values, and overflow. GitHub Actions runs formatting, vet, tests, and build checks.
