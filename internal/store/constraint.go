package store

import "strings"

// isUniqueViolation 判断 SQLite 错误是否为 UNIQUE 约束冲突。
// modernc.org/sqlite 的错误信息形如 "constraint failed: UNIQUE constraint failed: xxx"。
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") ||
		strings.Contains(msg, "constraint failed")
}

// isForeignKeyViolation 判断是否为外键约束冲突。
func isForeignKeyViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "FOREIGN KEY constraint failed")
}
