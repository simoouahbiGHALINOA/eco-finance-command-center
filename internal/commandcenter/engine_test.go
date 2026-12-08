package commandcenter

import (
	"errors"
	"testing"
)

func TestExecuteOrdersAndDeduplicatesCommands(t *testing.T) {
	result, err := Execute([]Command{
		{ID: "one", Action: "transaction", Priority: 2},
		{ID: "two", Action: "transaction", Priority: 5},
		{ID: "one", Action: "transaction", Priority: 9},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Accepted) != 2 || result.Accepted[0].ID != "two" {
		t.Fatalf("unexpected accepted commands: %#v", result.Accepted)
	}
	if len(result.Rejected) != 1 {
		t.Fatalf("unexpected rejected commands: %#v", result.Rejected)
	}
}

func TestExecuteRejectsInvalidCommands(t *testing.T) {
	_, err := Execute([]Command{{ID: "", Action: "transaction"}})
	if !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("Execute() error = %v, want invalid command", err)
	}
}
