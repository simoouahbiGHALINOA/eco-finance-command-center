package commandcenter

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

var ErrInvalidPosition = errors.New("invalid portfolio position snapshot")

type PositionSnapshot struct {
	PortfolioID  string
	PositionID   string
	Currency     string
	BookMinor    int64
	CustodyMinor int64
}

type Reconciliation struct {
	PortfolioID      string
	Currency         string
	BookMinor        int64
	CustodyMinor     int64
	DifferenceMinor  int64
	MatchedPositions int
	Exceptions       int
}

type positionKey struct {
	portfolioID string
	currency    string
	positionID  string
}

type portfolioKey struct {
	portfolioID string
	currency    string
}

func Reconcile(snapshots []PositionSnapshot) ([]Reconciliation, error) {
	totals := make(map[portfolioKey]*Reconciliation)
	seen := make(map[positionKey]struct{})
	for _, snapshot := range snapshots {
		if strings.TrimSpace(snapshot.PortfolioID) == "" ||
			strings.TrimSpace(snapshot.PositionID) == "" ||
			len(snapshot.Currency) != 3 ||
			snapshot.Currency != strings.ToUpper(snapshot.Currency) ||
			snapshot.BookMinor < 0 ||
			snapshot.CustodyMinor < 0 {
			return nil, fmt.Errorf("%w: portfolio, position, currency, and non-negative minor-unit values are required", ErrInvalidPosition)
		}
		for _, character := range snapshot.Currency {
			if character < 'A' || character > 'Z' {
				return nil, fmt.Errorf("%w: currency must be three uppercase ASCII letters", ErrInvalidPosition)
			}
		}
		key := positionKey{portfolioID: snapshot.PortfolioID, currency: snapshot.Currency, positionID: snapshot.PositionID}
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%w: duplicate position %q", ErrInvalidPosition, snapshot.PositionID)
		}
		seen[key] = struct{}{}

		groupKey := portfolioKey{portfolioID: snapshot.PortfolioID, currency: snapshot.Currency}
		total := totals[groupKey]
		if total == nil {
			total = &Reconciliation{PortfolioID: snapshot.PortfolioID, Currency: snapshot.Currency}
			totals[groupKey] = total
		}
		if snapshot.BookMinor > math.MaxInt64-total.BookMinor ||
			snapshot.CustodyMinor > math.MaxInt64-total.CustodyMinor {
			return nil, fmt.Errorf("%w: aggregate amount overflow", ErrInvalidPosition)
		}
		total.BookMinor += snapshot.BookMinor
		total.CustodyMinor += snapshot.CustodyMinor
		if snapshot.BookMinor == snapshot.CustodyMinor {
			total.MatchedPositions++
		} else {
			total.Exceptions++
		}
	}

	result := make([]Reconciliation, 0, len(totals))
	for _, total := range totals {
		if total.CustodyMinor >= total.BookMinor {
			total.DifferenceMinor = total.CustodyMinor - total.BookMinor
		} else {
			total.DifferenceMinor = -(total.BookMinor - total.CustodyMinor)
		}
		result = append(result, *total)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].PortfolioID == result[j].PortfolioID {
			return result[i].Currency < result[j].Currency
		}
		return result[i].PortfolioID < result[j].PortfolioID
	})
	return result, nil
}
