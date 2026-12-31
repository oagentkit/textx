package diffx

import "testing"

// TestHunkLinesContentLooksLikeHeader 回归 textx#183：hunk 体里的内容行不得被
// 当文件头解析。删除行内容以 "-- " 开头（SQL/Lua 注释）时 diff 行是 "--- …"，
// 新增行内容以 "++ " 开头时为 "+++ …"；旧实现把前者当 --- 头清零归属、后者当
// +++ 头改写为伪造路径，后续 hunk 静默丢失或挂错文件。
func TestHunkLinesContentLooksLikeHeader(t *testing.T) {
	diff := "diff --git a/q.sql b/q.sql\n" +
		"--- a/q.sql\n" +
		"+++ b/q.sql\n" +
		"@@ -1,3 +1,3 @@\n" +
		" select 1;\n" +
		"--- a comment removed (content was: -- a comment)\n" +
		"+++ added line starting with plus plus?\n" +
		" select 2;\n" +
		"@@ -10,2 +10,2 @@\n" +
		" select 3;\n" +
		" select 4;\n"
	got := HunkLines(diff)
	r := got["q.sql"]
	if len(r) != 2 || r[0] != (LineRange{1, 3}) || r[1] != (LineRange{10, 11}) {
		t.Fatalf("q.sql 区间错（hunk 体内容行被当文件头）: %v", got)
	}
	if len(got) != 1 {
		t.Fatalf("不该出现伪造路径: %v", got)
	}
}

// TestHunkLinesContentMinusHeaderKeepsOwner 仅含 "--- …" 内容行（删除 -- 注释）
// 时归属不得被清零，后续 hunk 仍归原文件。
func TestHunkLinesContentMinusHeaderKeepsOwner(t *testing.T) {
	diff := "diff --git a/x.lua b/x.lua\n" +
		"--- a/x.lua\n" +
		"+++ b/x.lua\n" +
		"@@ -1,2 +1,2 @@\n" +
		"--- lua comment\n" +
		" return 1\n" +
		"@@ -20 +20 @@\n" +
		"-return 2\n" +
		"+return 3\n"
	got := HunkLines(diff)
	r := got["x.lua"]
	if len(r) != 2 || r[0] != (LineRange{1, 2}) || r[1] != (LineRange{20, 20}) {
		t.Fatalf("x.lua 区间错（--- 内容行清零了归属）: %v", got)
	}
	if len(got) != 1 {
		t.Fatalf("多余归属项: %v", got)
	}
}

// TestHunkLinesContentPlusHeaderKeepsOwner 仅含 "+++ …" 内容行（新增 ++ 强调）
// 时不得改写成伪造路径。
func TestHunkLinesContentPlusHeaderKeepsOwner(t *testing.T) {
	diff := "diff --git a/doc.md b/doc.md\n" +
		"--- a/doc.md\n" +
		"+++ b/doc.md\n" +
		"@@ -1,2 +1,3 @@\n" +
		" title\n" +
		"++ emphasized line\n" +
		" tail\n" +
		"@@ -30 +31 @@\n" +
		"-old\n" +
		"+new\n"
	got := HunkLines(diff)
	r := got["doc.md"]
	if len(r) != 2 || r[0] != (LineRange{1, 3}) || r[1] != (LineRange{31, 31}) {
		t.Fatalf("doc.md 区间错（+++ 内容行改写了归属）: %v", got)
	}
	if len(got) != 1 {
		t.Fatalf("不该出现伪造路径: %v", got)
	}
}
