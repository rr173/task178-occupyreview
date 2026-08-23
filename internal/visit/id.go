package visit

import (
	"crypto/rand"
	"encoding/hex"
)

// newID 生成随机十六进制 ID。
func newID(prefix string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return prefix + "_" + hex.EncodeToString(b)
}
