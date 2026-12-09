package commandcenter

import (
	"errors"
	"testing"
	"time"
)

func TestBuildActionQueuePrioritizesStoreRisks(t *testing.T) {
	asOf := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	actions, err := BuildActionQueue(
		[]StockPosition{
			{StoreID: "north", SKU: "A-1", OnHand: 0, ReorderAt: 2, TargetStock: 12},
			{StoreID: "south", SKU: "B-2", OnHand: 2, ReorderAt: 3, TargetStock: 9},
			{StoreID: "north", SKU: "C-3", OnHand: 8, ReorderAt: 3, TargetStock: 10},
		},
		[]FulfillmentOrder{
			{ID: "order-late", StoreID: "west", DueAt: asOf.Add(-time.Hour), Status: "open"},
			{ID: "order-done", StoreID: "west", DueAt: asOf.Add(-time.Hour), Status: "fulfilled"},
			{ID: "order-today", StoreID: "west", DueAt: asOf, Status: "open"},
		},
		[]ShiftCoverage{{StoreID: "east", Required: 5, Scheduled: 3}},
		asOf,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) != 4 {
		t.Fatalf("got %d actions, want 4: %#v", len(actions), actions)
	}
	if actions[0].Kind != ActionReplenish || actions[0].Priority != PriorityCritical || actions[0].RecommendedUnits != 12 {
		t.Fatalf("first action = %#v, want critical replenishment for 12 units", actions[0])
	}
	if actions[1].Kind != ActionReplenish || actions[1].StoreID != "south" || actions[1].RecommendedUnits != 7 {
		t.Fatalf("second action = %#v, want south store replenishment for 7 units", actions[1])
	}
	if actions[2].Kind != ActionExpediteOrder || actions[2].Reference != "order-late" {
		t.Fatalf("third action = %#v, want overdue open order", actions[2])
	}
	if actions[3].Kind != ActionResolveCoverage || actions[3].RecommendedUnits != 2 {
		t.Fatalf("fourth action = %#v, want two additional shift staff", actions[3])
	}
}

func TestBuildActionQueueRejectsInvalidOrDuplicateRecords(t *testing.T) {
	asOf := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	_, err := BuildActionQueue(
		[]StockPosition{
			{StoreID: "north", SKU: "A-1", TargetStock: 5},
			{StoreID: "north", SKU: "A-1", TargetStock: 5},
		}, nil, nil, asOf,
	)
	if !errors.Is(err, ErrInvalidOperationsData) {
		t.Fatalf("BuildActionQueue() error = %v, want invalid operations data", err)
	}
	_, err = BuildActionQueue(nil, nil, nil, time.Time{})
	if !errors.Is(err, ErrInvalidOperationsData) {
		t.Fatalf("zero-time BuildActionQueue() error = %v, want invalid operations data", err)
	}
}
