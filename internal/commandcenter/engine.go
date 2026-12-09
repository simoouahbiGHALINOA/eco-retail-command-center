package commandcenter

import (
	"errors"
	"sort"
	"time"
)

var ErrInvalidOperationsData = errors.New("invalid retail operations data")

type StockPosition struct {
	StoreID     string
	SKU         string
	OnHand      int
	ReorderAt   int
	TargetStock int
}

type FulfillmentOrder struct {
	ID      string
	StoreID string
	DueAt   time.Time
	Status  string
}

type ShiftCoverage struct {
	StoreID   string
	Required  int
	Scheduled int
}

type ActionKind string

const (
	ActionReplenish       ActionKind = "replenish"
	ActionExpediteOrder   ActionKind = "expedite-order"
	ActionResolveCoverage ActionKind = "resolve-coverage"
	PriorityCritical                 = 1
	PriorityHigh                     = 2
	PriorityMedium                   = 3
)

type Action struct {
	Kind             ActionKind
	StoreID          string
	Reference        string
	Priority         int
	RecommendedUnits int
}

func BuildActionQueue(stocks []StockPosition, orders []FulfillmentOrder, coverage []ShiftCoverage, asOf time.Time) ([]Action, error) {
	if asOf.IsZero() {
		return nil, ErrInvalidOperationsData
	}

	actions := make([]Action, 0)
	seenStock := make(map[string]bool)
	for _, stock := range stocks {
		key := stock.StoreID + "\x00" + stock.SKU
		if stock.StoreID == "" || stock.SKU == "" || stock.OnHand < 0 ||
			stock.ReorderAt < 0 || stock.TargetStock < stock.ReorderAt || seenStock[key] {
			return nil, ErrInvalidOperationsData
		}
		seenStock[key] = true
		if stock.OnHand > stock.ReorderAt {
			continue
		}
		priority := PriorityHigh
		if stock.OnHand == 0 {
			priority = PriorityCritical
		}
		actions = append(actions, Action{
			Kind:             ActionReplenish,
			StoreID:          stock.StoreID,
			Reference:        stock.SKU,
			Priority:         priority,
			RecommendedUnits: stock.TargetStock - stock.OnHand,
		})
	}

	seenOrders := make(map[string]bool)
	for _, order := range orders {
		if order.ID == "" || order.StoreID == "" || order.DueAt.IsZero() || seenOrders[order.ID] {
			return nil, ErrInvalidOperationsData
		}
		if order.Status != "open" && order.Status != "fulfilled" && order.Status != "cancelled" {
			return nil, ErrInvalidOperationsData
		}
		seenOrders[order.ID] = true
		if order.Status == "open" && order.DueAt.Before(asOf) {
			actions = append(actions, Action{
				Kind:      ActionExpediteOrder,
				StoreID:   order.StoreID,
				Reference: order.ID,
				Priority:  PriorityHigh,
			})
		}
	}

	seenStores := make(map[string]bool)
	for _, shift := range coverage {
		if shift.StoreID == "" || shift.Required < 0 || shift.Scheduled < 0 || seenStores[shift.StoreID] {
			return nil, ErrInvalidOperationsData
		}
		seenStores[shift.StoreID] = true
		if shift.Scheduled < shift.Required {
			actions = append(actions, Action{
				Kind:             ActionResolveCoverage,
				StoreID:          shift.StoreID,
				Reference:        "shift",
				Priority:         PriorityMedium,
				RecommendedUnits: shift.Required - shift.Scheduled,
			})
		}
	}

	sort.Slice(actions, func(i, j int) bool {
		if actions[i].Priority != actions[j].Priority {
			return actions[i].Priority < actions[j].Priority
		}
		if actions[i].StoreID != actions[j].StoreID {
			return actions[i].StoreID < actions[j].StoreID
		}
		if actions[i].Reference != actions[j].Reference {
			return actions[i].Reference < actions[j].Reference
		}
		return actions[i].Kind < actions[j].Kind
	})
	return actions, nil
}
