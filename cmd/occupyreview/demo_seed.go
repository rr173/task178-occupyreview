package main

import (
	"context"
	"fmt"

	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/service"
	"task178-occupyreview/internal/visit"
)

// demoSeed 载入演示数据：三个样地、多轮访视、一个假设与一次已发布运行，
// 供审查页开箱即用。
func demoSeed(ctx context.Context, svc *service.Service) error {
	siteA, err := svc.Sites.Create(ctx, &model.Site{
		Code: "SITE-A", Name: "河东湿地 A", Latitude: 30.1, Longitude: 120.2,
		Region: "华东", Habitat: "芦苇湿地", SeasonStart: "2026-05-01", SeasonEnd: "2026-08-31",
		MinVisits: 3, TargetRounds: 3, BoundaryArea: 12.5, BoundaryNote: "样线 4 条",
	})
	if err != nil {
		return err
	}
	siteB, err := svc.Sites.Create(ctx, &model.Site{
		Code: "SITE-B", Name: "河西草地 B", Latitude: 30.3, Longitude: 120.5,
		Region: "华东", Habitat: "草地", SeasonStart: "2026-05-01", SeasonEnd: "2026-08-31",
		MinVisits: 3, TargetRounds: 3, BoundaryArea: 8.2, BoundaryNote: "样点 6 个",
	})
	if err != nil {
		return err
	}
	siteC, err := svc.Sites.Create(ctx, &model.Site{
		Code: "SITE-C", Name: "山坡灌丛 C", Latitude: 30.5, Longitude: 120.8,
		Region: "华东", Habitat: "灌丛", SeasonStart: "2026-05-01", SeasonEnd: "2026-08-31",
		MinVisits: 3, TargetRounds: 3, BoundaryArea: 20.0, BoundaryNote: "样带 2 条",
	})
	if err != nil {
		return err
	}

	items := []visit.ImportItem{
		mkVisitItem(siteA.ID, 1, "2026-05-10", "OBS-1", 1, 60, 2.0, 2),
		mkVisitItem(siteA.ID, 2, "2026-06-10", "OBS-1", 1, 55, 2.1, 2),
		mkVisitItem(siteA.ID, 3, "2026-07-10", "OBS-2", 1, 58, 1.9, 1),
		mkVisitItem(siteB.ID, 1, "2026-05-12", "OBS-3", 1, 45, 1.5, 1),
		mkVisitItem(siteB.ID, 2, "2026-06-12", "OBS-3", 0, 0, 0, 0),
		mkVisitItem(siteB.ID, 3, "2026-07-12", "OBS-3", 1, 50, 1.6, 1),
		mkVisitItem(siteC.ID, 1, "2026-05-15", "OBS-4", 1, 40, 1.2, 1),
		mkVisitItem(siteC.ID, 2, "2026-06-15", "OBS-4", 0, 38, 1.1, 1),
		mkVisitItem(siteC.ID, 3, "2026-07-15", "OBS-4", 0, 42, 1.3, 1),
	}
	if _, err := svc.Visits.Import(ctx, "demo-seed", items); err != nil {
		return fmt.Errorf("import demo visits: %w", err)
	}

	// B 第 2 轮努力量缺失 -> 标不可用，演示排除路径。
	visitsB, _ := svc.Store.ListVisits(siteB.ID, 0)
	for _, v := range visitsB {
		if v.Round == 2 {
			if _, err := svc.Visits.MarkUnavailable(ctx, v.ID, "effort_gap"); err != nil {
				return err
			}
		}
	}

	asm, err := svc.Assumptions.Create(ctx, &model.Assumption{
		SiteID: siteA.ID, Name: "默认占据模型", Desc: "恒定检测、独立访视、季节窗口、观察者覆盖、协变量无缺失",
		ConstDetect: true, IndepVisits: true, SeasonWindow: true, ObserverCover: true, NoCovariateGap: true,
	})
	if err != nil {
		return err
	}
	if _, err := svc.Assumptions.RunChecks(ctx, asm.ID); err != nil {
		return err
	}
	if _, err := svc.Assumptions.Approve(ctx, asm.ID); err != nil {
		return err
	}
	run, err := svc.CreateRun(ctx, asm.ID, siteA.ID, "demo-run", 2026)
	if err != nil {
		return err
	}
	sites, err := svc.Store.ListSites()
	if err != nil {
		return err
	}
	ids := make([]string, 0)
	for _, site := range sites {
		visits, err := svc.Store.ListVisits(site.ID, 0)
		if err != nil {
			return err
		}
		for _, v := range visits {
			if v.State != model.VisitUnavailable {
				ids = append(ids, v.ID)
			}
		}
	}
	if err := svc.Review.BuildInputSet(ctx, run.ID, ids); err != nil {
		return err
	}
	if _, err := svc.FitPipeline(ctx, run.ID); err != nil {
		return err
	}
	if _, err := svc.Review.Publish(ctx, run.ID); err != nil {
		return err
	}
	return nil
}

// mkVisitItem 构造导入项。
func mkVisitItem(siteID string, round int, date, observer string, result model.DetectionResult,
	minutes int, distanceKm float64, observers int) visit.ImportItem {
	return visit.ImportItem{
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
