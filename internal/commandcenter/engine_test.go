package commandcenter

import (
	"errors"
	"reflect"
	"testing"
)

func TestReconcileGroupsPortfolioSnapshotsDeterministically(t *testing.T) {
	result, err := Reconcile([]PositionSnapshot{
		{PortfolioID: "portfolio-b", PositionID: "fund-1", Currency: "USD", BookMinor: 1200, CustodyMinor: 1200},
		{PortfolioID: "portfolio-a", PositionID: "fund-2", Currency: "EUR", BookMinor: 500, CustodyMinor: 450},
		{PortfolioID: "portfolio-a", PositionID: "fund-1", Currency: "USD", BookMinor: 800, CustodyMinor: 825},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []Reconciliation{
		{PortfolioID: "portfolio-a", Currency: "EUR", BookMinor: 500, CustodyMinor: 450, DifferenceMinor: -50, Exceptions: 1},
		{PortfolioID: "portfolio-a", Currency: "USD", BookMinor: 800, CustodyMinor: 825, DifferenceMinor: 25, Exceptions: 1},
		{PortfolioID: "portfolio-b", Currency: "USD", BookMinor: 1200, CustodyMinor: 1200, MatchedPositions: 1},
	}
	if !reflect.DeepEqual(result, want) {
		t.Fatalf("Reconcile() = %#v, want %#v", result, want)
	}
}

func TestReconcileRejectsDuplicateAndInvalidSnapshots(t *testing.T) {
	duplicate := PositionSnapshot{PortfolioID: "p", PositionID: "x", Currency: "USD", BookMinor: 1, CustodyMinor: 1}
	for _, snapshots := range [][]PositionSnapshot{
		{duplicate, duplicate},
		{{PortfolioID: "p", PositionID: "x", Currency: "usd", BookMinor: 1, CustodyMinor: 1}},
		{{PortfolioID: "p", PositionID: "x", Currency: "USD", BookMinor: -1}},
	} {
		if _, err := Reconcile(snapshots); !errors.Is(err, ErrInvalidPosition) {
			t.Fatalf("Reconcile(%#v) error = %v, want ErrInvalidPosition", snapshots, err)
		}
	}
}

func TestReconcileRejectsAggregateOverflow(t *testing.T) {
	_, err := Reconcile([]PositionSnapshot{
		{PortfolioID: "p", PositionID: "x", Currency: "USD", BookMinor: int64(^uint64(0) >> 1), CustodyMinor: 1},
		{PortfolioID: "p", PositionID: "y", Currency: "USD", BookMinor: 1, CustodyMinor: 1},
	})
	if !errors.Is(err, ErrInvalidPosition) {
		t.Fatalf("Reconcile() error = %v, want aggregate overflow", err)
	}
}

func TestReconcileEmptyInput(t *testing.T) {
	result, err := Reconcile(nil)
	if err != nil || len(result) != 0 {
		t.Fatalf("Reconcile(nil) = %#v, %v; want empty result", result, err)
	}
}
