package spill

// 存档名字符集与提示定位符同集用例（textx#153）：Save/ValidateName 放行的
// 每一个名字都必须能经 TruncHint→ParseHint 无损往返——此前空格/CJK/冒号等
// 被 pathx.IsSafeFileName 放行，而提示定位符只认 [A-Za-z0-9._-]，往返后定位符
// 被静默截断（可撞上同会话另一份存档）或整个丢失。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oekit/pkg/errors"
)

// TestNameCharsetMatchesHintLocator 判据收口：放行的名字必往返无损，
// 字符集之外的名字在写侧 ValidateName/Save 一律拒收（读侧对盘上既有旧存档
// 只读兼容见 #160，legacy_name_compat_test.go）。
func TestNameCharsetMatchesHintLocator(t *testing.T) {
	legal := []string{
		"plain-archive.txt", "archive.log", "a_b-c.1", "_x", "X.Y-Z_09",
		"1760000000000000000-spill.txt",
	}
	for _, name := range legal {
		if err := ValidateName(name); err != nil {
			t.Fatalf("合法名 %q 应通过 ValidateName，得到 %v", name, err)
		}
		hint := TruncHint(TruncNote{Omit: 7, Total: 100, Retrievable: true, Name: name})
		loc, tr := ParseHint(hint)
		if !tr || loc != name {
			t.Fatalf("合法名 %q 往返不符: loc=%q tr=%v", name, loc, tr)
		}
	}

	/// 此前被 pathx.IsSafeFileName 放行、但提示定位符字符集之外的名字：收口后拒收。
	illegal := []string{
		"archive.log 备份", "日志-2026.txt", "a b.txt", "a:b.txt", "a+b.txt",
		" x.txt", "x.txt ", "a\tb.txt", "a\nb.txt",
	}
	for _, name := range illegal {
		err := ValidateName(name)
		if err == nil {
			t.Fatalf("字符集外名字 %q 应被拒收（否则提示定位符往返会截断/丢失）", name)
		}
		if !errors.Is(err, ErrBadName) {
			t.Fatalf("字符集外名字 %q 应判 ErrBadName，得到 %v", name, err)
		}
		root := t.TempDir()
		if _, err := Save(root, "s1", name, strings.NewReader("x")); !errors.Is(err, ErrBadName) {
			t.Fatalf("Save(%q) 应判 ErrBadName，得到 %v", name, err)
		}
		ents, rerr := os.ReadDir(filepath.Join(root, "s1"))
		if rerr != nil && !os.IsNotExist(rerr) {
			t.Fatalf("读取落盘目录失败: %v", rerr)
		}
		if len(ents) != 0 {
			t.Fatalf("Save(%q) 被拒后不应留下文件: %v", name, ents)
		}
	}
}

// TestSaveRejectsNameThatWouldTruncateLocator 复现 issue #153 场景：旧判据放行
// "archive.log 备份" 并落盘，TruncHint 渲染后 ParseHint 只取到前缀 "archive.log"
// ——同会话恰好有旧存档 "archive.log" 时按结构化定位符取回读到的是**另一份存档**。
// 收口后该名在写侧即被拒收（不落盘）；读侧对盘上已存在的旧非 ASCII 名只读兼容
// （textx#160），此名盘上不存在 ⇒ 取不到，但报的是「存档不存在」而非 ErrBadName。
func TestSaveRejectsNameThatWouldTruncateLocator(t *testing.T) {
	root := t.TempDir()
	if _, err := Save(root, "sess-1", "archive.log", strings.NewReader("OLD-ARCHIVE-CONTENT")); err != nil {
		t.Fatalf("前置失效: Save(旧存档) 失败: %v", err)
	}

	const newName = "archive.log 备份"
	if err := ValidateName(newName); !errors.Is(err, ErrBadName) {
		t.Fatalf("ValidateName(%q) 应判 ErrBadName，得到 %v", newName, err)
	}
	if _, err := Save(root, "sess-1", newName, strings.NewReader("NEW-ARCHIVE-CONTENT")); !errors.Is(err, ErrBadName) {
		t.Fatalf("Save(%q) 应判 ErrBadName，得到 %v", newName, err)
	}
	if _, err := ReadPage(root, "sess-1", newName, 0, 100); err == nil || errors.Is(err, ErrBadName) {
		t.Fatalf("ReadPage(%q) 盘上无此存档应报不存在而非 ErrBadName，得到 %v", newName, err)
	}

	// CJK 名同型：旧判据放行、定位符整个丢失
	const cjkName = "日志-2026.txt"
	if _, err := Save(root, "sess-1", cjkName, strings.NewReader("x")); !errors.Is(err, ErrBadName) {
		t.Fatalf("Save(%q) 应判 ErrBadName，得到 %v", cjkName, err)
	}

	// 旧存档不受影响，清单只有它一份
	items, err := List(root, "sess-1")
	if err != nil || len(items) != 1 || items[0].Name != "archive.log" {
		t.Fatalf("清单不符: %+v err=%v", items, err)
	}
}

// TestLegalNameFullChainSaveHintParseRead 合法名全链路：Save 落盘 → TruncHint
// 渲染提示 → ParseHint 取回定位符 → ReadPage 取回**同一份**内容。
func TestLegalNameFullChainSaveHintParseRead(t *testing.T) {
	root := t.TempDir()
	const name = "archive-2026.12.26_01.log"
	const body = "全文内容甲乙丙"
	if _, err := Save(root, "s", name, strings.NewReader(body)); err != nil {
		t.Fatalf("落盘失败: %v", err)
	}
	hint := TruncHint(TruncNote{Omit: 1, Total: 10, Retrievable: true, Name: name})
	loc, tr := ParseHint(hint)
	if !tr || loc != name {
		t.Fatalf("提示定位符往返不符: loc=%q tr=%v（want %q）", loc, tr, name)
	}
	pg, err := ReadPage(root, "s", loc, 0, 100)
	if err != nil || pg.Content != body {
		t.Fatalf("按定位符取回不符: %+v err=%v", pg, err)
	}
}
