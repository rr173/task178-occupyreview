package model

import "testing"

func TestSiteValidateSeasonWindow(t *testing.T) {
	// 跨年窗口：start 月-日（11-01）晚于 end 月-日（02-28），合法。
	crossYear := &Site{
		Code: "S1", Name: "样地一", Latitude: 30, Longitude: 120,
		MinVisits: 1, TargetRounds: 1,
		SeasonStart: "2026-11-01", SeasonEnd: "2026-02-28",
	}
	if err := crossYear.Validate(); err != nil {
		t.Fatalf("cross-year season window rejected: %v", err)
	}
	// 同年窗口：start 月-日早于 end 月-日，合法。
	sameYear := &Site{
		Code: "S2", Name: "样地二", Latitude: 30, Longitude: 120,
		MinVisits: 1, TargetRounds: 1,
		SeasonStart: "2026-05-01", SeasonEnd: "2026-08-31",
	}
	if err := sameYear.Validate(); err != nil {
		t.Fatalf("same-year season window rejected: %v", err)
	}
	// 仅配置 start：只校验格式。
	oneEnd := &Site{
		Code: "S3", Name: "样地三", Latitude: 30, Longitude: 120,
		MinVisits: 1, TargetRounds: 1,
		SeasonStart: "2026-11-01",
	}
	if err := oneEnd.Validate(); err != nil {
		t.Fatalf("single-end season window rejected: %v", err)
	}
}

func TestSiteValidateSeasonWindowBadFormat(t *testing.T) {
	bad := &Site{
		Code: "S1", Name: "样地一", Latitude: 30, Longitude: 120,
		MinVisits: 1, TargetRounds: 1,
		SeasonStart: "2026-13-01", SeasonEnd: "2026-08-31",
	}
	if err := bad.Validate(); err == nil {
		t.Fatalf("invalid season_start format accepted")
	}
	bad2 := &Site{
		Code: "S2", Name: "样地二", Latitude: 30, Longitude: 120,
		MinVisits: 1, TargetRounds: 1,
		SeasonStart: "2026-05-01", SeasonEnd: "2026/08/31",
	}
	if err := bad2.Validate(); err == nil {
		t.Fatalf("invalid season_end format accepted")
	}
}
