package site

import (
	"errors"
	"testing"

	"task178-occupyreview/internal/model"
)

func TestValidateSeasonWindowSameYear(t *testing.T) {
	site := &model.Site{SeasonStart: "2026-05-01", SeasonEnd: "2026-08-31"}
	cases := map[string]bool{
		"2026-05-01": false, // 排除 start 当日
		"2026-05-02": true,
		"2026-07-10": true,
		"2026-08-31": true, // 包含 end 当日
		"2026-09-01": false,
		"2026-04-30": false,
	}
	for date, want := range cases {
		err := ValidateSeasonWindow(site, date)
		got := err == nil
		if got != want {
			t.Fatalf("same-year %s: in-window=%v want %v (err=%v)", date, got, want, err)
		}
	}
}

func TestValidateSeasonWindowCrossYear(t *testing.T) {
	// 跨年冬季窗口：11-01 .. 次年 02-28。
	site := &model.Site{SeasonStart: "2026-11-01", SeasonEnd: "2027-02-28"}
	cases := map[string]bool{
		"2026-11-01": false, // 排除 start 当日
		"2026-11-02": true,
		"2026-12-15": true,
		"2027-01-10": true,
		"2027-02-28": true, // 包含 end 当日
		"2027-03-01": false,
		"2026-10-31": false,
	}
	for date, want := range cases {
		err := ValidateSeasonWindow(site, date)
		got := err == nil
		if got != want {
			t.Fatalf("cross-year %s: in-window=%v want %v (err=%v)", date, got, want, err)
		}
	}
}

func TestValidateSeasonWindowCyclicAcrossYears(t *testing.T) {
	// 年内循环窗口：配置年份无关，任何年份的冬季日期都应落在窗口内。
	// start 月-日（11-01）晚于 end 月-日（02-28）-> 跨年分支。
	site := &model.Site{SeasonStart: "2026-11-01", SeasonEnd: "2026-02-28"}
	within := []string{"2025-12-15", "2027-01-05", "2020-11-02", "2030-02-28"}
	for _, date := range within {
		if err := ValidateSeasonWindow(site, date); err != nil {
			t.Fatalf("cyclic within %s rejected: %v", date, err)
		}
	}
	outside := []string{"2025-10-31", "2027-03-01", "2020-05-10"}
	for _, date := range outside {
		if err := ValidateSeasonWindow(site, date); err == nil {
			t.Fatalf("cyclic outside %s unexpectedly accepted", date)
		}
	}
}

func TestValidateSeasonWindowFullYear(t *testing.T) {
	// start 与 end 同日 -> 窗口覆盖全年。
	site := &model.Site{SeasonStart: "2026-03-01", SeasonEnd: "2026-03-01"}
	for _, date := range []string{"2025-01-01", "2026-12-31", "2027-06-15", "2026-03-01"} {
		if err := ValidateSeasonWindow(site, date); err != nil {
			t.Fatalf("full-year %s rejected: %v", date, err)
		}
	}
}

func TestValidateSeasonWindowUnconfigured(t *testing.T) {
	site := &model.Site{}
	if err := ValidateSeasonWindow(site, "2026-06-01"); err != nil {
		t.Fatalf("unconfigured window should pass, got %v", err)
	}
}

func TestValidateSeasonWindowBadDate(t *testing.T) {
	site := &model.Site{SeasonStart: "2026-05-01", SeasonEnd: "2026-08-31"}
	err := ValidateSeasonWindow(site, "not-a-date")
	if err == nil || !errors.Is(err, model.ErrInvalidField) {
		t.Fatalf("bad date should yield ErrInvalidField, got %v", err)
	}
}
