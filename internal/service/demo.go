package service

import (
	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/visit"
)

// visitImportItem 复用 visit 包的批量导入项类型。
type visitImportItem = visit.ImportItem

// mkVisit 构造一条带努力量的导入访视。
func mkVisit(siteID string, round int, date, observer string, result model.DetectionResult,
	minutes int, distanceKm float64, observers int) visitImportItem {
	return visitImportItem{
		Visit: &model.Visit{
			SiteID: siteID, Round: round, PlannedDate: date, ObservedAt: date,
			ObserverID: observer, Result: result,
		},
		Effort: &model.Effort{
			Minutes: minutes, DistanceKm: distanceKm, Observers: observers,
			Method: "point_count", CoveragePercent: 100,
		},
	}
}

// mkVisitNoEffort 构造一条无努力量的导入访视。
func mkVisitNoEffort(siteID string, round int, date, observer string, result model.DetectionResult) visitImportItem {
	return visitImportItem{
		Visit: &model.Visit{
			SiteID: siteID, Round: round, PlannedDate: date, ObservedAt: date,
			ObserverID: observer, Result: result,
		},
	}
}
