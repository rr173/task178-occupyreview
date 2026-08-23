package site

import (
	"crypto/rand"
	"encoding/hex"
)

// newID 生成 16 字节随机十六进制 ID，带类型前缀便于审计。
func newID(prefix string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return prefix + "_" + hex.EncodeToString(b)
}
