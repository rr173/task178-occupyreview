package model

import "testing"

func TestSiteStateTransitions(t *testing.T) {
	s := &Site{State: SitePending}
	if !s.CanTransitionTo(SiteSurveyable) {
		t.Fatalf("pending -> surveyable should be allowed")
	}
	if s.CanTransitionTo(SiteInsufficient) {
		t.Fatalf("pending -> insufficient should be forbidden")
	}
	s.State = SiteSurveyable
	if !s.CanTransitionTo(SiteSealed) {
		t.Fatalf("surveyable -> sealed should be allowed")
	}
}

// 相同状态迁移必须被接受，以保证状态机幂等：重复调用同一迁移不应被错误拒绝。
func TestSiteStateTransitionsIdempotent(t *testing.T) {
	for state := range SiteStateTransitions {
		s := &Site{State: state}
		if !s.CanTransitionTo(state) {
			t.Fatalf("same-state transition %q -> %q should be allowed (idempotent)", state, state)
		}
	}
}
