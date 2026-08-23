package model

import (
	"fmt"
	"strings"
	"time"
)

// SiteState 描述样地（调查单元）的生命周期。
type SiteState string

const (
	SitePending      SiteState = "pending"      // 待配置：尚未定义调查轮次
	SiteSurveyable   SiteState = "surveyable"   // 可调查：配置完成，允许导入访视
	SiteInsufficient SiteState = "insufficient" // 数据不足：访视不足以拟合模型
	SiteSealed       SiteState = "sealed"       // 已封存：禁止新增访视与修改
)

// Site 是一个野外调查单元：拥有边界摘要、调查轮次配置与运行状态。
type Site struct {
	ID           string    `json:"id"`
	Code         string    `json:"code"`          // 样地编号，唯一
	Name         string    `json:"name"`          // 样地名称
	Latitude     float64   `json:"latitude"`      // 纬度（十进制度）
	Longitude    float64   `json:"longitude"`     // 经度（十进制度）
	Region       string    `json:"region"`        // 行政/生态区域
	Habitat      string    `json:"habitat"`       // 生境类型
	SeasonStart  string    `json:"season_start"`  // 季节窗口起始（YYYY-MM-DD）
	SeasonEnd    string    `json:"season_end"`    // 季节窗口结束（YYYY-MM-DD）
	MinVisits    int       `json:"min_visits"`    // 最少重复访视次数
	TargetRounds int       `json:"target_rounds"` // 目标调查轮次
	BoundaryArea float64   `json:"boundary_area"` // 边界摘要：面积（ha）
	BoundaryNote string    `json:"boundary_note"` // 边界摘要：说明
	State        SiteState `json:"state"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Validate 校验样地字段合法性。
func (s *Site) Validate() error {
	if strings.TrimSpace(s.Code) == "" {
		return ErrFieldRequired("code")
	}
	if s.Latitude < -90 || s.Latitude > 90 {
		return fmt.Errorf("%w: latitude %v out of range", ErrInvalidField, s.Latitude)
	}
	if s.Longitude < -180 || s.Longitude > 180 {
		return fmt.Errorf("%w: longitude %v out of range", ErrInvalidField, s.Longitude)
	}
	if s.MinVisits < 1 {
		return fmt.Errorf("%w: min_visits must be >= 1", ErrInvalidField)
	}
	if s.TargetRounds < 1 {
		return fmt.Errorf("%w: target_rounds must be >= 1", ErrInvalidField)
	}
	if s.SeasonStart != "" && s.SeasonEnd != "" && s.SeasonStart > s.SeasonEnd {
		return fmt.Errorf("%w: season_start must not be after season_end", ErrInvalidField)
	}
	if s.BoundaryArea < 0 {
		return fmt.Errorf("%w: boundary_area must be >= 0", ErrInvalidField)
	}
	return nil
}

// SiteStateTransitions 定义样地状态机的合法迁移表。
var SiteStateTransitions = map[SiteState][]SiteState{
	SitePending:      {SiteSurveyable, SiteSealed},
	SiteSurveyable:   {SiteInsufficient, SiteSealed},
	SiteInsufficient: {SiteSurveyable, SiteSealed},
	SiteSealed:       {},
}

// CanTransitionTo 判断样地状态迁移是否合法。
// 相同状态视为合法（幂等），与 ModelRun/Assumption 一致，避免重复迁移被错误拒绝。
func (s *Site) CanTransitionTo(next SiteState) bool {
	if s.State == next {
		return true
	}
	for _, allowed := range SiteStateTransitions[s.State] {
		if allowed == next {
			return true
		}
	}
	return false
}
