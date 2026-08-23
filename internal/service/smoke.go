package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/store"
)

// SmokeTest 端到端自检：与需求「端到端场景」对齐。
// 场景：三个样地多轮访视 → 一轮努力量缺失标不可用 → 模型可审查 →
// 批准排除异常观察者记录并发布 → 新增访视形成新运行，旧概率与决定可追溯。
//
// 同时验证持久化与重启恢复：写库 -> 关闭 -> 重开同一文件 -> 数据仍在。
func SmokeTest(ctx context.Context, dbPath string) error {
	// 阶段 0：清理旧库，保证自检从干净状态开始。
	_ = os.Remove(dbPath)
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")

	st, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("smoke open: %w", err)
	}
	svc := New(st)

	// 阶段 1：创建三个样地。
	siteA, err := svc.Sites.Create(ctx, &model.Site{
		Code: "SITE-A", Name: "河东湿地 A", Latitude: 30.1, Longitude: 120.2,
		Region: "华东", Habitat: "芦苇湿地", SeasonStart: "2026-05-01", SeasonEnd: "2026-08-31",
		MinVisits: 3, TargetRounds: 3, BoundaryArea: 12.5, BoundaryNote: "样线 4 条",
	})
	if err != nil {
		return fmt.Errorf("smoke create siteA: %w", err)
	}
	siteB, err := svc.Sites.Create(ctx, &model.Site{
		Code: "SITE-B", Name: "河西草地 B", Latitude: 30.3, Longitude: 120.5,
		Region: "华东", Habitat: "草地", SeasonStart: "2026-05-01", SeasonEnd: "2026-08-31",
		MinVisits: 3, TargetRounds: 3, BoundaryArea: 8.2, BoundaryNote: "样点 6 个",
	})
	if err != nil {
		return fmt.Errorf("smoke create siteB: %w", err)
	}
	siteC, err := svc.Sites.Create(ctx, &model.Site{
		Code: "SITE-C", Name: "山坡灌丛 C", Latitude: 30.5, Longitude: 120.8,
		Region: "华东", Habitat: "灌丛", SeasonStart: "2026-05-01", SeasonEnd: "2026-08-31",
		MinVisits: 3, TargetRounds: 3, BoundaryArea: 20.0, BoundaryNote: "样带 2 条",
	})
	if err != nil {
		return fmt.Errorf("smoke create siteC: %w", err)
	}

	// 阶段 2：导入多轮访视。A 全部检测；B 两检测一未检测；C 一检测两未检测。
	// 其中 B 第 2 轮的努力量缺失（后续标记不可用），C 第 3 轮为匿名观察者（观察者覆盖问题）。
	items := []visitImportItem{
		mkVisit(siteA.ID, 1, "2026-05-10", "OBS-1", 1, 60, 2.0, 2),
		mkVisit(siteA.ID, 2, "2026-06-10", "OBS-1", 1, 55, 2.1, 2),
		mkVisit(siteA.ID, 3, "2026-07-10", "OBS-2", 1, 58, 1.9, 1),
		mkVisit(siteB.ID, 1, "2026-05-12", "OBS-3", 1, 45, 1.5, 1),
		mkVisitNoEffort(siteB.ID, 2, "2026-06-12", "OBS-3", 0),
		mkVisit(siteB.ID, 3, "2026-07-12", "OBS-3", 1, 50, 1.6, 1),
		mkVisit(siteC.ID, 1, "2026-05-15", "OBS-4", 1, 40, 1.2, 1),
		mkVisit(siteC.ID, 2, "2026-06-15", "OBS-4", 0, 38, 1.1, 1),
		mkVisit(siteC.ID, 3, "2026-07-15", "", 0, 42, 1.3, 1), // 匿名观察者
	}
	ev, err := svc.Visits.Import(ctx, "smoke-demo", items)
	if err != nil {
		return fmt.Errorf("smoke import: %w", err)
	}
	if ev.Imported != 9 || ev.Skipped != 0 || ev.Rejected != 0 {
		return fmt.Errorf("smoke import counts unexpected: %+v", ev)
	}

	// 阶段 3：B 第 2 轮努力量缺失 -> 标记不可用。
	visitsB, _ := svc.Store.ListVisits(siteB.ID, 0)
	marked := false
	for _, v := range visitsB {
		if v.Round == 2 {
			if _, err := svc.Visits.MarkUnavailable(ctx, v.ID, "effort_gap"); err != nil {
				return fmt.Errorf("smoke mark unavailable: %w", err)
			}
			marked = true
		}
	}
	if !marked {
		return fmt.Errorf("smoke: siteB round2 visit not found")
	}

	// 阶段 4：创建假设并运行检查。
	asm, err := svc.Assumptions.Create(ctx, &model.Assumption{
		SiteID: siteA.ID, Name: "默认占据模型", Desc: "恒定检测、独立访视、季节窗口、观察者覆盖、协变量无缺失",
		ConstDetect: true, IndepVisits: true, SeasonWindow: true, ObserverCover: true, NoCovariateGap: true,
	})
	if err != nil {
		return fmt.Errorf("smoke create assumption: %w", err)
	}
	checkRes, err := svc.Assumptions.RunChecks(ctx, asm.ID)
	if err != nil {
		return fmt.Errorf("smoke run checks: %w", err)
	}
	if checkRes.Fail() {
		// 匿名观察者会使覆盖检查降级为 warning；此处不应出现 violation。
		return fmt.Errorf("smoke: assumption unexpectedly violated: %+v", checkRes.Checks)
	}

	// 阶段 5：批准假设。
	if _, err := svc.Assumptions.Approve(ctx, asm.ID); err != nil {
		return fmt.Errorf("smoke approve assumption: %w", err)
	}

	// 阶段 6：创建运行并拟合。
	run1, err := svc.CreateRun(ctx, asm.ID, siteA.ID, "run-1", 42)
	if err != nil {
		return fmt.Errorf("smoke create run1: %w", err)
	}
	if err := svc.buildRunInputFromVisits(ctx, run1.ID); err != nil {
		return fmt.Errorf("smoke build input set: %w", err)
	}
	summary, err := svc.FitPipeline(ctx, run1.ID)
	if err != nil {
		return fmt.Errorf("smoke fit run1: %w", err)
	}
	if summary == "" {
		return fmt.Errorf("smoke: empty fit summary")
	}

	// 阶段 7：排除异常观察者记录（OBS-X 为假设的异常观察者，这里排除 C 的匿名访视）并重新拟合。
	visitsC, _ := svc.Store.ListVisits(siteC.ID, 0)
	var anonVisit string
	for _, v := range visitsC {
		if v.ObserverID == "" {
			anonVisit = v.ID
		}
	}
	if anonVisit == "" {
		return fmt.Errorf("smoke: anonymous visit not found")
	}
	if _, err := svc.Review.CreateExclusion(ctx, run1.ID, anonVisit, "observer_bias", "匿名观察者记录，覆盖不可信"); err != nil {
		return fmt.Errorf("smoke create exclusion: %w", err)
	}
	if _, err := svc.Review.ApplyExclusions(ctx, run1.ID); err != nil {
		return fmt.Errorf("smoke apply exclusions: %w", err)
	}
	if _, err := svc.FitPipeline(ctx, run1.ID); err != nil {
		return fmt.Errorf("smoke refit run1: %w", err)
	}

	// 阶段 8：发布运行（快照不可变）。
	snap, err := svc.Review.Publish(ctx, run1.ID)
	if err != nil {
		return fmt.Errorf("smoke publish run1: %w", err)
	}
	if snap.RunID != run1.ID || snap.InputSetID == "" {
		return fmt.Errorf("smoke: bad snapshot %+v", snap)
	}

	// 阶段 9：新增访视形成新运行；旧运行与快照不可变。
	newVisit := mkVisit(siteC.ID, 4, "2026-08-10", "OBS-5", 1, 60, 2.0, 1)
	if _, err := svc.Visits.Import(ctx, "smoke-extra", []visitImportItem{newVisit}); err != nil {
		return fmt.Errorf("smoke import extra: %w", err)
	}
	run2, err := svc.CreateRun(ctx, asm.ID, siteA.ID, "run-2", 7)
	if err != nil {
		return fmt.Errorf("smoke create run2: %w", err)
	}
	if err := svc.buildRunInputFromVisits(ctx, run2.ID); err != nil {
		return fmt.Errorf("smoke build input set run2: %w", err)
	}
	if _, err := svc.FitPipeline(ctx, run2.ID); err != nil {
		return fmt.Errorf("smoke fit run2: %w", err)
	}
	// run1 已发布，无法再修改。
	_, err = svc.Review.CreateExclusion(ctx, run1.ID, anonVisit, "other", "尝试修改已发布运行")
	if err == nil {
		return fmt.Errorf("smoke: published run unexpectedly mutable")
	}

	// 阶段 10：验证快照可追溯与运行比较。
	if _, err := svc.Review.Snapshot(ctx, run1.ID); err != nil {
		return fmt.Errorf("smoke snapshot: %w", err)
	}
	cmp, err := svc.CompareRuns(ctx, run1.ID, run2.ID)
	if err != nil {
		return fmt.Errorf("smoke compare: %w", err)
	}
	if cmp["base_run_id"] != run1.ID {
		return fmt.Errorf("smoke: compare base wrong")
	}

	// 阶段 11：持久化与重启恢复验证。
	// 记录关键数据量 -> 关闭 -> 重开同一文件 -> 断言一致。
	siteCountBefore, _ := svc.Store.CountTable("sites")
	visitCountBefore, _ := svc.Store.CountTable("visits")
	snapCountBefore, _ := svc.Store.CountTable("publish_snapshots")
	runCountBefore, _ := svc.Store.CountTable("model_runs")
	// 从数据库读取最新拟合摘要（内存对象可能未随流水线刷新）。
	run1Latest, err := svc.Store.GetRun(run1.ID)
	if err != nil {
		return fmt.Errorf("smoke reload before close: %w", err)
	}
	fitBefore := run1Latest.FitSummary

	if err := st.Close(); err != nil {
		return fmt.Errorf("smoke close: %w", err)
	}
	st2, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("smoke reopen: %w", err)
	}
	defer st2.Close()
	svc2 := New(st2)

	siteCountAfter, _ := svc2.Store.CountTable("sites")
	visitCountAfter, _ := svc2.Store.CountTable("visits")
	snapCountAfter, _ := svc2.Store.CountTable("publish_snapshots")
	runCountAfter, _ := svc2.Store.CountTable("model_runs")
	run1Reloaded, err := svc2.Store.GetRun(run1.ID)
	if err != nil {
		return fmt.Errorf("smoke reload run: %w", err)
	}
	if run1Reloaded.State != model.RunPublished || run1Reloaded.FitSummary != fitBefore {
		return fmt.Errorf("smoke: reloaded run mismatch: %s vs %s", run1Reloaded.State, run1Reloaded.FitSummary)
	}
	if siteCountAfter != siteCountBefore || visitCountAfter != visitCountBefore ||
		snapCountAfter != snapCountBefore || runCountAfter != runCountBefore {
		return fmt.Errorf("smoke: restart recovery failed: sites %d/%d visits %d/%d snapshots %d/%d runs %d/%d",
			siteCountAfter, siteCountBefore, visitCountAfter, visitCountBefore,
			snapCountAfter, snapCountBefore, runCountAfter, runCountBefore)
	}

	// 阶段 12：结果合理性与可追溯审计。
	diag, err := svc2.DiagnosticsForRun(ctx, run1.ID)
	if err != nil {
		return fmt.Errorf("smoke diagnostics: %w", err)
	}
	if diag.Psi <= 0 || diag.Psi >= 1 || diag.P <= 0 || diag.P >= 1 {
		return fmt.Errorf("smoke: psi/p out of range: %f/%f", diag.Psi, diag.P)
	}
	exclusions, err := svc2.Store.ListExclusions(run1.ID)
	if err != nil || len(exclusions) == 0 {
		return fmt.Errorf("smoke: exclusion decisions lost after restart")
	}
	if filepath.Base(dbPath) == "" {
		return fmt.Errorf("smoke: bad db path")
	}
	return nil
}
