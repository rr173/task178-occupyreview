package model

import (
	"errors"
	"fmt"
)

// 领域错误集合：HTTP 层据此映射状态码。
var (
	ErrNotFound       = errors.New("not found")
	ErrConflict       = errors.New("conflict")
	ErrInvalidField   = errors.New("invalid field")
	ErrBadState       = errors.New("invalid state transition")
	ErrForbidden      = errors.New("operation forbidden by business rule")
	ErrDuplicate      = errors.New("duplicate record")
	ErrInsufficientData = errors.New("insufficient data")
)

// ErrFieldRequired 构造字段缺失错误。
func ErrFieldRequired(field string) error {
	return fmt.Errorf("%w: %s is required", ErrInvalidField, field)
}

// ErrInvalidValue 构造非法值错误。
func ErrInvalidValue(field string, value any) error {
	return fmt.Errorf("%w: %s has invalid value %v", ErrInvalidField, field, value)
}

// ErrStateTransition 构造非法状态迁移错误。
func ErrStateTransition(from, to any) error {
	return fmt.Errorf("%w: cannot transition from %v to %v", ErrBadState, from, to)
}

// ErrPublishedImmutable 构造发布快照不可变错误。
func ErrPublishedImmutable(kind, id string) error {
	return fmt.Errorf("%w: %s %s is published and immutable", ErrForbidden, kind, id)
}

// ErrDuplicateFingerprint 构造幂等冲突错误。
func ErrDuplicateFingerprint(fp string) error {
	return fmt.Errorf("%w: visit fingerprint %s already imported", ErrDuplicate, fp)
}

// 常见不可变对象。
const (
	KindRun     = "run"
	KindSite    = "site"
	KindAssumption = "assumption"
)
