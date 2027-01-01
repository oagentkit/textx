// lines.go —— 行号标注（文本行 → 带 4 位宽行号前缀）。
package textutil

import (
	"fmt"
	"strings"
)

// nearLineBreak 返回 s[i:] 中首个行终止符的相对位置与宽度（无则 -1,0）。
// 行边界与 conversation/sessionref 同口径：LF、CRLF（一个终止符）、裸 CR、
// U+0085(NEL)、U+2028(LS)、U+2029(PS)。
func nearLineBreak(s string, i int) (idx, width int) {
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '\n':
			return j - i, 1
		case '\r':
			if j+1 < len(s) && s[j+1] == '\n' {
				return j - i, 2
			}
			return j - i, 1
		case 0xC2: // U+0085 NEL（C2 85）
			if j+1 < len(s) && s[j+1] == 0x85 {
				return j - i, 2
			}
		case 0xE2: // U+2028 LS / U+2029 PS（E2 80 A8 / E2 80 A9）
			if j+2 < len(s) && s[j+1] == 0x80 && (s[j+2] == 0xA8 || s[j+2] == 0xA9) {
				return j - i, 3
			}
		}
	}
	return -1, 0
}

// NumberLines 逐行加 4 位宽行号前缀（"   1|"）。
// 用途：给 agent 的文件内容原文加行号——无行号原文会逼模型凭空编造
// file:line 证据；行号前缀必须先于任何截断。尾随换行不产生幽灵空行。
//
// 行边界与 conversation/sessionref 同口径（textx#187）：LF / CRLF / 裸 CR /
// U+0085(NEL) / U+2028(LS) / U+2029(PS)；输出行间统一用 \n，行内容不携带
// 行终止符（CRLF 不残留 \r）。
func NumberLines(s string) string {
	if s == "" {
		return ""
	}
	var lines []string
	start := 0
	for i := 0; i < len(s); {
		idx, width := nearLineBreak(s, i)
		if idx < 0 {
			break
		}
		lines = append(lines, s[start:i+idx])
		i += idx + width
		start = i
		if i == len(s) {
			// 尾随一个行终止符不产生幽灵空行（与旧 TrimSuffix("\n") 语义一致）。
			goto done
		}
	}
	lines = append(lines, s[start:])

done:
	var b strings.Builder
	for i, ln := range lines {
		fmt.Fprintf(&b, "%4d|%s\n", i+1, ln)
	}
	return strings.TrimRight(b.String(), "\n")
}
