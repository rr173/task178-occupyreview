package model_test

import (
	"testing"
	"task178-occupyreview/internal/model"
)

func TestBug01_AssumptionSameStateIsIdempotent(t *testing.T) {
	a := &model.Assumption{State: model.AssumptionApproved}
	if !a.CanTransitionTo(model.AssumptionApproved) {
		t.Fatal("same-state assumption transition must be idempotently allowed")
	}
}
