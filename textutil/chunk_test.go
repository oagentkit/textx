package textutil

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestChunkLinesPacksToTarget(t *testing.T) {
	md := "第一行\n第二行\n第三行\n第四行\n"
	chunks := ChunkLines(md, 12, 400)
	if len(chunks) == 0 {
		t.Fatal("应产出分片")
	}
	// join 严格还原
	if got := strings.Join(chunks, ""); got != md {
		t.Fatalf("join 应严格等于原文，得到 %q", got)
	}
	// 每片不超过 target（rune）
	for i, c := range chunks {
		if n := len([]rune(c)); n > 12 {
			t.Fatalf("片 %d 超过 target：%d rune", i, n)
		}
	}
}

func TestChunkLinesHardSplitsLongLine(t *testing.T) {
	long := strings.Repeat("字", 500)
	chunks := ChunkLines(long, 160, 400)
	total := ""
	for _, c := range chunks {
		total += c
		if len([]rune(c)) > 400 {
			t.Fatalf("硬切上限失效：片长 %d", len([]rune(c)))
		}
	}
	if total != long {
		t.Fatal("硬切后 join 仍应还原全文")
	}
	// 硬切片独立成片（flush 后不入后续凑片缓冲）
	if chunks[0] != strings.Repeat("字", 400) {
		t.Fatalf("首片应为 400 rune 硬切，实际 %d", len([]rune(chunks[0])))
	}
}

func TestChunkLinesKeepsTableRowsIntact(t *testing.T) {
	row := "| 列1 | 列2 | 列3 |\n"
	chunks := ChunkLines(strings.Repeat(row, 3), 45, 400)
	for _, c := range chunks {
		if strings.Contains(c, "\n") && !strings.HasSuffix(c, "\n") {
			t.Fatalf("片不应在行中间断裂：%q", c)
		}
	}
}

func TestChunkLinesEmpty(t *testing.T) {
	if got := ChunkLines("   \n  ", 160, 400); got != nil {
		t.Fatalf("空白文本应返回 nil，得到 %v", got)
	}
}

func TestChunkLinesDefaults(t *testing.T) {
	// target/hard<=0 走缺省（160/400）：500 rune 单行被 400 硬切
	chunks := ChunkLines(strings.Repeat("字", 500), 0, 0)
	if len([]rune(chunks[0])) != 400 {
		t.Fatalf("缺省 hard=400 未生效：%d", len([]rune(chunks[0])))
	}
}

// TestChunkLinesDefaultConstants 缺省参数导出成常量后，值本身与「缺省分支真的
// 用它们」都要钉住（textx#129）——常量漂了或缺省分支绕开常量，测试即红。
func TestChunkLinesDefaultConstants(t *testing.T) {
	if DefaultChunkTarget != 160 || DefaultChunkHard != 400 {
		t.Fatalf("缺省常量漂移：target=%d hard=%d", DefaultChunkTarget, DefaultChunkHard)
	}
	src := strings.Repeat("字", 500) + "\n" + strings.Repeat("短", 10)
	a := ChunkLines(src, 0, 0)
	b := ChunkLines(src, DefaultChunkTarget, DefaultChunkHard)
	if len(a) != len(b) {
		t.Fatalf("缺省分支应等价于显式传缺省常量：%d vs %d 片", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("缺省分支第 %d 片与显式常量不符", i)
		}
	}
}

// TestChunkLinesBlankTextContract 空白文本返回 nil（片集合为空），此时往返契约
// 不适用——godoc 已把这条限定写死，测试钉住行为与文档一致（textx#129）。
//
// 裁决记录：行为不变（既有测试早已钉死 nil），改的是文档——把「往返契约适用
// 于非空白输入」这条限定补进 godoc，而不是把空白输入改成返回原文单片。
func TestChunkLinesBlankTextContract(t *testing.T) {
	for _, blank := range []string{"", " ", "\n", "   \n  ", "\t\t"} {
		got := ChunkLines(blank, 160, 400)
		if got != nil {
			t.Fatalf("空白输入 %q 应返回 nil，得到 %v", blank, got)
		}
		// 契约在空白输入上不适用：join(片) != 原文，且这不是「丢内容」——
		// 片集合为空即「无内容可切」，消费方归并得到空串。
		if joined := strings.Join(got, ""); joined != "" {
			t.Fatalf("空白输入 %q 的归并结果应为空串，得到 %q", blank, joined)
		}
	}
	// 非空白输入（含首尾空白）往返契约仍然成立——限定只针对 TrimSpace 后为空。
	nonBlank := "  \n首行\n尾行\n  "
	if joined := strings.Join(ChunkLines(nonBlank, 160, 400), ""); joined != nonBlank {
		t.Fatalf("非空白输入 join 应严格等于原文，得到 %q", joined)
	}
}

func TestClampRuneBoundary(t *testing.T) {
	s := "中文abc" // 6+3=9 字节：中文各 3 字节
	if got := ClampRuneBoundary(s, 4); got != 3 {
		t.Fatalf("切进中文字符应回退到边界，得到 %d", got)
	}
	if got := ClampRuneBoundary(s, 3); got != 3 {
		t.Fatalf("边界处不动，得到 %d", got)
	}
	if got := ClampRuneBoundary(s, 100); got != len(s) {
		t.Fatalf("超长应钳到 len(s)，得到 %d", got)
	}
	if got := ClampRuneBoundary(s, 0); got != 0 {
		t.Fatalf("0 应返回 0，得到 %d", got)
	}
}

// TestClampRuneBoundaryForward 前向原语的边界用例（textx#130）：切点落在
// 续字节中间时前进到**下一个** rune 起点；已在起点时不动；越界钳到 len(s)；
// 尾部是坏 UTF-8 时如实前进到末尾。
func TestClampRuneBoundaryForward(t *testing.T) {
	s := "中文abc" // 中(3)+文(3)+abc(3) = 9 字节；中=0..2 文=3..5 a=6 b=7 c=8
	cases := []struct {
		name string
		in   string
		n    int
		want int
	}{
		{"起点不动", s, 0, 0},
		{"中文第 1 字节→下一个起点", s, 1, 3},
		{"中文第 2 字节→下一个起点", s, 2, 3},
		{"已是起点不动", s, 3, 3},
		{"文第 1 字节→a", s, 4, 6},
		{"文第 2 字节→a", s, 5, 6},
		{"ASCII 内不动", s, 7, 7},
		{"末字节不动", s, 8, 8},
		{"等于长度→长度", s, 9, 9},
		{"超长→长度", s, 100, 9},
		{"负数→0", s, -1, 0},
		{"空串", "", 0, 0},
		{"空串超界", "", 5, 0},
		{"尾部坏 UTF-8→末尾", "a\x80\x80", 1, 3},
	}
	for _, c := range cases {
		if got := ClampRuneBoundaryForward(c.in, c.n); got != c.want {
			t.Errorf("%s: ClampRuneBoundaryForward(%q, %d) = %d, want %d",
				c.name, c.in, c.n, got, c.want)
		}
	}
}

// TestClampRuneBoundaryDual 两向原语互为对偶：回退向 ≤ n、前向向 ≥ n，
// 且落点必是 rune 起点——切点两侧都合法，坏 UTF-8 除外（如实钳到边界）。
func TestClampRuneBoundaryDual(t *testing.T) {
	s := "中文字符串abc混排"
	for n := 0; n <= len(s); n++ {
		back := ClampRuneBoundary(s, n)
		fwd := ClampRuneBoundaryForward(s, n)
		if back > n || fwd < n {
			t.Fatalf("n=%d: 回退 %d / 前向 %d 越界", n, back, fwd)
		}
		if back < len(s) && !utf8.RuneStart(s[back]) {
			t.Fatalf("n=%d: 回退落点 %d 不是 rune 起点", n, back)
		}
		if fwd < len(s) && !utf8.RuneStart(s[fwd]) {
			t.Fatalf("n=%d: 前向落点 %d 不是 rune 起点", n, fwd)
		}
	}
}

func TestEstTokensCJK(t *testing.T) {
	if got := EstTokensCJK(""); got != 0 {
		t.Fatalf("空串应为 0，得到 %d", got)
	}
	// 纯中文：8 字 ×2 单位 = 16 units → 16/3+1 = 6（纯 rune 口径只给 3——中文低估的修正点）
	if got := EstTokensCJK("诊断结论完整覆盖"); got != 6 {
		t.Fatalf("中文估算漂移，得到 %d", got)
	}
	// 纯 ASCII：13 runes → 13/3+1 = 5（两口径一致）
	if got := EstTokensCJK("hello world!!"); got != 5 {
		t.Fatalf("英文估算漂移，得到 %d", got)
	}
	// 全角标点按 2 计
	if got := EstTokensCJK("，："); got != 2 { // 4 units/3+1 = 2
		t.Fatalf("全角标点应按 2 计，得到 %d", got)
	}
}

// TestChunkLinesRealBoundMaxTargetHard（textx#87）：三方承诺（godoc/README/测试）
// 的真实上界钉源——单行（含行尾换行）落进 (target, hard] 时整行成片、片长可到
// hard；超 hard 在 hard 硬切；全短行输入上界收紧回 target。join 恒还原原文。
// （旧夹具每行仅 3 rune，绕开了触发区，契约断言不具备把关能力。）
func TestChunkLinesRealBoundMaxTargetHard(t *testing.T) {
	const target, hard = 160, 400
	bound := max(target, hard)
	mk := map[string]string{
		"单行=target含换行(target+1)":  strings.Repeat("字", target) + "\n",
		"单行300rune∈(target,hard]": strings.Repeat("字", 300) + "\n",
		"单行=hard":                 strings.Repeat("字", hard) + "\n",
		"单行>hard":                 strings.Repeat("字", hard+1),
		"短行夹长行混合":                 strings.Repeat("短行\n", 5) + strings.Repeat("长", 300) + "\n" + strings.Repeat("短行\n", 5),
	}
	for name, src := range mk {
		chunks := ChunkLines(src, target, hard)
		if got := strings.Join(chunks, ""); got != src {
			t.Fatalf("%s: join 应严格等于原文", name)
		}
		for i, c := range chunks {
			if n := len([]rune(c)); n > bound {
				t.Fatalf("%s: 片 %d 超 max(target,hard)=%d：%d rune", name, i, bound, n)
			}
		}
	}

	// 对照组：全部单行（含换行）≤ target ⇒ 凑片路径上界收紧回 target。
	short := strings.Repeat("短内容行\n", 40)
	for i, c := range ChunkLines(short, target, hard) {
		if n := len([]rune(c)); n > target {
			t.Fatalf("全短行片 %d 超 target：%d rune", i, n)
		}
	}

	// 消费方要严格上界 R：传 target=hard=R 两档合一。
	strict := strings.Repeat("字", hard+57)
	for i, c := range ChunkLines(strict, bound, bound) {
		if n := len([]rune(c)); n > bound {
			t.Fatalf("target=hard 严格上界失效，片 %d：%d rune", i, n)
		}
	}
}
