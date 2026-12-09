package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-retail-command-center/internal/commandcenter"
)

func main() {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	actions, err := commandcenter.BuildActionQueue(
		[]commandcenter.StockPosition{
			{StoreID: "store-01", SKU: "COFFEE-12", OnHand: 0, ReorderAt: 4, TargetStock: 18},
			{StoreID: "store-02", SKU: "TEA-08", OnHand: 3, ReorderAt: 5, TargetStock: 15},
		},
		[]commandcenter.FulfillmentOrder{
			{ID: "pickup-204", StoreID: "store-01", DueAt: now.Add(-30 * time.Minute), Status: "open"},
		},
		[]commandcenter.ShiftCoverage{
			{StoreID: "store-02", Required: 6, Scheduled: 4},
		},
		now,
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Retail operations action queue (synthetic data):")
	for _, action := range actions {
		fmt.Printf("- priority=%d kind=%s store=%s reference=%s recommended_units=%d\n",
			action.Priority, action.Kind, action.StoreID, action.Reference, action.RecommendedUnits)
	}
}
