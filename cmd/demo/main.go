package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-finance-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "transaction", Priority: 5},
		{ID: "secondary", Action: "transaction", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Financial operations: %v\n", result.Accepted)
}
