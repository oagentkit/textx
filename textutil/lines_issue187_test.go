package textutil

import "testing"

// #187 NumberLines 行边界与 conversation/sessionref 同口径：六种行终止符都断行，
// 输出行间统一为 \n，不残留 \r。
func TestNumberLinesLineBoundaries(t *testing.T) {
	seps := []struct {
		name string
		sep  string
	}{
		{"LF", "\n"},
		{"CRLF", "\r\n"},
		{"裸CR", "\r"},
		{"NEL", "\u0085"},
		{"LS", "\u2028"},
		{"PS", "\u2029"},
	}
	for _, sz := range seps {
		t.Run(sz.name, func(t *testing.T) {
			got := NumberLines("a" + sz.sep + "b")
			want := "   1|a\n   2|b"
			if got != want {
				t.Fatalf("NumberLines(a%s b) = %q，期望 %q", sz.name, got, want)
			}
			gotTrail := NumberLines("a" + sz.sep)
			if gotTrail != "   1|a" {
				t.Fatalf("尾随 %s 不应产生幽灵空行：%q", sz.name, gotTrail)
			}
			if sz.sep == "\r\n" || sz.sep == "\r" {
				for _, bad := range []string{"\r"} {
					if contains(got, bad) {
						t.Fatalf("输出不应残留 %q：%q", bad, got)
					}
				}
			}
		})
	}
}

// 既有 LF 语义保持：内部空行保留、空串返回空、单换行为一空行。
func TestNumberLinesExistingCompat(t *testing.T) {
	if got := NumberLines("package main\n\nfunc A() {}"); got != "   1|package main\n   2|\n   3|func A() {}" {
		t.Fatalf("内部空行/缩进兼容被破坏：%q", got)
	}
	if got := NumberLines("x\n"); got != "   1|x" {
		t.Fatalf("尾随 LF 兼容被破坏：%q", got)
	}
	if got := NumberLines(""); got != "" {
		t.Fatalf("空串应返回空：%q", got)
	}
	if got := NumberLines("\n"); got != "   1|" {
		t.Fatalf("单换行行为变化：%q", got)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
