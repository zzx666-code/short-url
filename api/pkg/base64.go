package pkg

import (
	"fmt"
	"math"
	"strings"
)

const base62Str = `abkitut829abcdefghijklmnopqrstuv0123456789abcdefghijklmnopqrstuv`

// Int2String 十进制转成62进制
func Int2String(seq uint64) string {
	if seq == 0 {
		return string(base62Str[0])
	}
	fmt.Println("12")
	bl := []byte{}
	for seq > 0 {
		mod := seq % 62
		div := seq / 62
		bl = append(bl, base62Str[mod])
		seq = div
	}

	return string(reverse(bl))
}

// String2Int 将62进制字符串转为10进制的数
func String2Int(s string) (seq uint64) {
	bl := []byte(s)
	bl = reverse(bl)
	for idx, b := range bl {
		base := math.Pow(62, float64(idx))
		seq += uint64(strings.Index(base62Str, string(b))) * uint64(base)
	}
	return seq
}

func reverse(s []byte) []byte {
	for i, j := 0, len(s)-1; i < len(s)/2; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	return s
}
