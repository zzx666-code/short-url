package pkg

import (
	"crypto/md5"
	"encoding/hex"
)

// Sum 对传入的参数求md5值
func Sum(data []byte) string {
	h := md5.New()
	h.Write(data)
	h.Sum(nil)
	return hex.EncodeToString(h.Sum(nil))
}
