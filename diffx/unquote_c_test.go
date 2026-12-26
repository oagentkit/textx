package diffx

// unquoteC 的 git 字母转义全集用例（textx#154）：git quote_two 对控制字符除
// \ooo 八进制外还产出 \a \b \f \v \r 字母转义；此前 switch 缺失这几种，
// 落进 default 被保留成字面「反斜杠+字母」——解析出的路径与真实仓库路径不相等，
// 下游按路径查 map 静默落空、整块 diff 丢失。

import (
	"strings"
	"testing"
)

// TestUnquoteCGitLetterEscapes 逐形态判据：同一字节的八进制形态与字母形态必须
// 解析出同一个真实路径（含被转义的控制字符本身）。
func TestUnquoteCGitLetterEscapes(t *testing.T) {
	cases := []struct {
		name   string
		quoted string // git 输出的字面形态（反引号里的 \a 是反斜杠+字母）
		want   string
	}{
		{"\\a BEL 0x07", "bel\\ax.go", "bel\x07x.go"},
		{"\\b BS 0x08", "bs\\bx.go", "bs\x08x.go"},
		{"\\f FF 0x0C", "ff\\fx.go", "ff\x0cx.go"},
		{"\\v VT 0x0B", "vt\\vx.go", "vt\x0bx.go"},
		{"\\r CR 0x0D", "cr\\rx.go", "cr\x0dx.go"},
		// 既有行为不得回退。
		{"\\n LF 0x0A", "lf\\nx.go", "lf\x0ax.go"},
		{"\\t TAB 0x09", "tab\\tx.go", "tab\x09x.go"},
		{"\\\" 引号", "q\\\"q.go", "q\"q.go"},
		{"\\\\ 反斜杠", "s\\\\s.go", "s\\s.go"},
		// 无法识别的转义保守原样保留。
		{"未知转义原样保留", "u\\qx.go", "u\\qx.go"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := unquoteC(c.quoted); got != c.want {
				t.Fatalf("unquoteC(%q) = %q，want %q", c.quoted, got, c.want)
			}
		})
	}
}

// TestDiffPathGitLetterEscapesEndToEnd 端到端：真实 git 对控制字符文件名输出
// `+++ "b/bel\ax.go"`，DiffPath 必须还原成含真实控制字符的仓库路径——与八进制
// 形态（同字节）相等；SplitUnifiedDiff 的 map 键也必须是真实路径（不再静默落空）。
func TestDiffPathGitLetterEscapesEndToEnd(t *testing.T) {
	real := "bel\x07x.go"
	diffAlpha := "diff --git a/x b/x\n" +
		"+++ \"b/bel\\ax.go\"\n" +
		"@@ -1 +1 @@\n-a\n+b\n"
	if got := DiffPath(diffAlpha); got != real {
		t.Fatalf("DiffPath(\\a 形态) = %q，want %q", got, real)
	}

	// 八进制形态（同一字节）与字母形态必须同解
	diffOctal := "diff --git a/x b/x\n" +
		"+++ \"b/bel\\007x.go\"\n" +
		"@@ -1 +1 @@\n-a\n+b\n"
	if got := DiffPath(diffOctal); got != real {
		t.Fatalf("DiffPath(八进制形态) = %q，want %q", got, real)
	}

	// 下游 map 匹配：键就是真实仓库路径
	blocks := SplitUnifiedDiff(diffAlpha)
	if _, ok := blocks[real]; !ok {
		t.Fatalf("SplitUnifiedDiff 键应含真实路径 %q，实得 %v", real, keysOf(blocks))
	}
}

func keysOf(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// TestDiffPathMoreGitLetterEscapes \b（退格）在 +++ 头行同型：与 issue 探针对齐。
func TestDiffPathMoreGitLetterEscapes(t *testing.T) {
	realBS := "bs\x08x.go"
	diffBS := "diff --git a/x b/x\n" +
		"+++ \"b/bs\\bx.go\"\n" +
		"@@ -1 +1 @@\n-a\n+b\n"
	got := DiffPath(diffBS)
	if got != realBS {
		t.Fatalf("DiffPath(\\b 形态) = %q，want %q", got, realBS)
	}
	// 解析结果不得残留字面转义序列
	if strings.ContainsRune(got, '\\') {
		t.Fatalf("解析结果残留反斜杠: %q", got)
	}
}
