package spill

// 读侧兼容旧版落盘的非 ASCII 名存档（textx#160）：v0.16.x 及以前的 Save 只委托
// pathx.IsSafeFileName，CJK/带空格名字合法落盘；#153 收窄写侧字符集到 [A-Za-z0-9._-]
// 后，读侧不能跟着拒——否则会话目录里「List 列得出、ReadPage 恒报 ErrBadName」。
// 判据：读侧只守安全守卫 pathx.IsSafeFileName（危险名照旧拒）；写侧保持严格。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oekit/pkg/errors"
)

// legacyNames 是 v0.16.x 及以前可以经 Save 合法落盘、但不在 #153 写侧字符集内的名字。
func legacyNames() []string {
	return []string{"日志-2026.txt", "archive.log 备份", "报告 2026.txt"}
}

// TestLegacyNonAsciiNameListedAndReadable 手工落盘旧版名字（模拟升级前已存在的存档）：
// List 全列出，ReadPage 对每个名字都能读回原内容；ASCII 名对照正常；会话隔离照旧。
func TestLegacyNonAsciiNameListedAndReadable(t *testing.T) {
	root := t.TempDir()
	dir, err := SessionDir(root, "sess-1")
	if err != nil {
		t.Fatalf("SessionDir: %v", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	want := map[string]string{"plain.txt": "CONTENT-plain.txt"}
	for _, name := range legacyNames() {
		want[name] = "OLD-CONTENT-" + name
	}
	for name, body := range want {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("write %q: %v", name, err)
		}
	}

	items, err := List(root, "sess-1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	listed := make(map[string]bool, len(items))
	for _, it := range items {
		listed[it.Name] = true
	}
	for name := range want {
		if !listed[name] {
			t.Fatalf("List 应列出口 %q，得到 %+v", name, items)
		}
	}

	for name, body := range want {
		pg, err := ReadPage(root, "sess-1", name, 0, 0)
		if err != nil {
			t.Fatalf("ReadPage(%q) 旧存档应读得回，得到 %v", name, err)
		}
		if pg.Name != name || pg.Content != body || !pg.EOF {
			t.Fatalf("ReadPage(%q) 不符: %+v", name, pg)
		}
	}

	// 会话隔离对旧名同样生效：别的会话读不到本会话的旧存档。
	if _, err := ReadPage(root, "sess-2", "日志-2026.txt", 0, 0); err == nil || errors.Is(err, ErrBadName) {
		t.Fatalf("他会话读旧存档应报不存在（隔离），得到 %v", err)
	}
}

// TestReadSideStillRejectsDangerousNames 读侧放宽的只是「字符集」一维：安全守卫
// pathx.IsSafeFileName 照旧——分隔符/点段/绝对路径/盘符/空名一律 ErrBadName。
func TestReadSideStillRejectsDangerousNames(t *testing.T) {
	root := t.TempDir()
	dir, err := SessionDir(root, "sess-1")
	if err != nil {
		t.Fatalf("SessionDir: %v", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// 会话目录外/内的诱饵文件，确认越界名不会命中它们。
	if err := os.WriteFile(filepath.Join(root, "outside.txt"), []byte("SECRET"), 0o644); err != nil {
		t.Fatalf("write outside: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "neighbor.txt"), []byte("NEIGHBOR"), 0o644); err != nil {
		t.Fatalf("write neighbor: %v", err)
	}

	bad := []string{
		"", ".", "..",
		"../outside.txt", "../../outside.txt",
		"sess-1/neighbor.txt", "sub/neighbor.txt",
		`..\outside.txt`, `sess-1\neighbor.txt`,
		filepath.Join(root, "outside.txt"),
		"/etc/passwd", "C:outside.txt",
	}
	for _, name := range bad {
		if _, err := ReadPage(root, "sess-1", name, 0, 0); !errors.Is(err, ErrBadName) {
			t.Fatalf("危险名 %q 应被读侧拒为 ErrBadName，得到 %v", name, err)
		}
	}
}

// TestWriteSideStillStrictOnLegacyNames 读侧兼容不放宽写侧：#153 的严格字符集
// 判据不变，Save/ValidateName 对旧版放行过的 CJK/带空格名仍判 ErrBadName。
func TestWriteSideStillStrictOnLegacyNames(t *testing.T) {
	for _, name := range legacyNames() {
		if err := ValidateName(name); !errors.Is(err, ErrBadName) {
			t.Fatalf("ValidateName(%q) 应仍判 ErrBadName，得到 %v", name, err)
		}
		root := t.TempDir()
		if _, err := Save(root, "s1", name, strings.NewReader("x")); !errors.Is(err, ErrBadName) {
			t.Fatalf("Save(%q) 应仍判 ErrBadName，得到 %v", name, err)
		}
		if ents, _ := os.ReadDir(filepath.Join(root, "s1")); len(ents) != 0 {
			t.Fatalf("Save(%q) 被拒后不应留下文件: %v", name, ents)
		}
	}
}
