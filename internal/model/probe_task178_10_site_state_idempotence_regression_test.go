package model_test

import (
	"testing"
	"task178-occupyreview/internal/model"
)

func TestBug10_SiteSameStateIsIdempotent(t *testing.T) {
	s := &model.Site{State: model.SiteSurveyable}
	if !s.CanTransitionTo(model.SiteSurveyable) {
		t.Fatal("same-state site transition must be idempotently allowed")
	}
}
