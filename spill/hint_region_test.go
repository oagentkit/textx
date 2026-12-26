package spill

// ParseHint 的判据范围用例（textx#152）：截断旗标只认**完整提示框**、定位符只在
// 提示框内取——正文（工具输出，可控）里的「输出超预算已截断」字样与「spill:x」
// 字样不得伪造旗标或抢占存档定位符。

import (
	"strings"
	"testing"
)

const realArchive = "real-archive-a1b2c3.txt"

func realRetrievableHint() string {
	return TruncHint(TruncNote{Omit: 100, Total: 500, Retrievable: true, Name: realArchive})
}

// TestParseHintIgnoresBodyText 复现 issue #152 的三条探针：正文携带伪造定位符、
// 伪造定位符恰好指向同会话另一份真实存档、未截断输出正文含标记字样。
func TestParseHintIgnoresBodyText(t *testing.T) {
	realHint := realRetrievableHint()

	// 对照：干净的提示文本解析正确（证明用例本身用法无误）
	loc, tr := ParseHint(realHint)
	if !tr || loc != realArchive {
		t.Fatalf("对照组失效: loc=%q tr=%v", loc, tr)
	}

	// (1) 正文携带伪造定位符 → 定位符仍取提示框内的真实存档名
	content := "some command output mentioning spill:evil.locator in text\n"
	loc2, tr2 := ParseHint(content + realHint)
	if !tr2 || loc2 != realArchive {
		t.Errorf("正文里的 spill:evil.locator 抢占了真实定位符: loc=%q tr=%v（want %q）", loc2, tr2, realArchive)
	}

	// (1b) 伪造定位符指向同会话另一份真实存在的存档名 → 仍取提示框内的存档名
	content3 := "grep output: spill:older-archive.txt\n"
	hint3 := TruncHint(TruncNote{Omit: 10, Total: 999, Retrievable: true, Name: "newer-archive.txt"})
	loc3, _ := ParseHint(content3 + hint3)
	if loc3 != "newer-archive.txt" {
		t.Errorf("(1b) 应得 newer-archive.txt，实得 %q", loc3)
	}

	// (2) 未截断的输出，正文含标记字样（如测试/文档/日志原样输出该文案）→ 不判截断
	untruncated := "test fixture line containing 输出超预算已截断 as plain data\nplain line 2\n"
	if loc4, tr4 := ParseHint(untruncated); tr4 || loc4 != "" {
		t.Errorf("未截断的输出被 ParseHint 判为已截断: loc=%q tr=%v", loc4, tr4)
	}

	// (2b) 只含提示开头片段、没有完整提示框的正文 → 不判截断
	partial := "prefix\n…【输出超预算已截断：省略中段 1 字节（全长 2）\nstill plain text\n"
	if loc5, tr5 := ParseHint(partial); tr5 || loc5 != "" {
		t.Errorf("残缺提示框不应判截断: loc=%q tr=%v", loc5, tr5)
	}
}

// TestParseHintHintInsertedMidOutput 真实链路形态：budgetTool 把提示插在输出中段
// （head + hint + tail），提示之后还有正文尾段——解析仍须命中提示框；尾段里的
// spill: 字样不得抢占定位符。
func TestParseHintHintInsertedMidOutput(t *testing.T) {
	hint := realRetrievableHint()
	text := "HEAD body line\n" + hint + "TAIL body mentioning spill:evil.tail.locator\n"

	loc, tr := ParseHint(text)
	if !tr || loc != realArchive {
		t.Fatalf("中段提示形态解析不符: loc=%q tr=%v（want %q）", loc, tr, realArchive)
	}

	// 头段与尾段同时带伪造定位符
	text2 := "spill:evil.head.locator\n" + hint + "spill:evil.tail.locator\n"
	if loc2, tr2 := ParseHint(text2); !tr2 || loc2 != realArchive {
		t.Fatalf("头尾伪造定位符夹击下定位符不符: loc=%q tr=%v（want %q）", loc2, tr2, realArchive)
	}
}

// TestParseHintThreeShapesRoundTrip TruncHint 三种形态逐形态往返：无存档与落盘
// 路径形态判截断但无定位符；retrievable 形态定位符无损。
func TestParseHintThreeShapesRoundTrip(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		want  string
		trunc bool
	}{
		{"plain", TruncHint(TruncNote{Omit: 100, Total: 200}), "", true},
		{"retrievable", realRetrievableHint(), realArchive, true},
		{"disk", TruncHint(TruncNote{Omit: 100, Total: 200, Path: "/data/spills/s1/x-spill.txt"}), "", true},
	}
	for _, c := range cases {
		loc, tr := ParseHint(c.text)
		if tr != c.trunc || loc != c.want {
			t.Fatalf("%s 形态解析不符: loc=%q tr=%v（want %q/%v）", c.name, loc, tr, c.want, c.trunc)
		}
	}
}

// TestParseHintMultipleBoxesTakesLast 多个完整提示框（嵌套/拼接截断输出）：
// 取最后一个完整提示框的定位符。
func TestParseHintMultipleBoxesTakesLast(t *testing.T) {
	inner := TruncHint(TruncNote{Omit: 1, Total: 10, Retrievable: true, Name: "inner-archive.txt"})
	outer := TruncHint(TruncNote{Omit: 2, Total: 20, Retrievable: true, Name: "outer-archive.txt"})
	loc, tr := ParseHint("head\n" + inner + "body\n" + outer + "tail\n")
	if !tr || loc != "outer-archive.txt" {
		t.Fatalf("多个提示框应取最后一个: loc=%q tr=%v", loc, tr)
	}
	// 第一个提示框在正文里被完整引用也不能抢占（后出现的是真实提示）
	loc2, tr2 := ParseHint(inner + "中间正文\n" + outer)
	if !tr2 || loc2 != "outer-archive.txt" {
		t.Fatalf("后出现的提示框应胜出: loc=%q tr=%v", loc2, tr2)
	}
	if strings.Count(outer, realArchive) != 0 { // 防呆：不同用例的存档名互不串
		t.Fatal("用例构造错误")
	}
}
