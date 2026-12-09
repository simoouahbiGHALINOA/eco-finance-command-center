package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-finance-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Reconcile([]commandcenter.PositionSnapshot{
		{PortfolioID: "sample-retirement", PositionID: "sample-fund-a", Currency: "USD", BookMinor: 125000, CustodyMinor: 125000},
		{PortfolioID: "sample-retirement", PositionID: "sample-fund-b", Currency: "USD", BookMinor: 50000, CustodyMinor: 49900},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Synthetic portfolio position reconciliation (minor currency units):")
	for _, row := range result {
		fmt.Printf("%s %s book=%d custody=%d difference=%d exceptions=%d\n",
			row.PortfolioID, row.Currency, row.BookMinor, row.CustodyMinor, row.DifferenceMinor, row.Exceptions)
	}
}
