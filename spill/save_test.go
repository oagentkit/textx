package spill

// 写侧原语的判据用例（textx#132）：落盘路径与读侧同一份判据、非法名拒收、
// 错误上下文带路径。写侧此前不在单源内，宿主只能在本包外重写目录拼装与
// 文件名净化——这组用例把那份判据钉在本包内。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oekit/pkg/errors"
)

// TestSaveRoundTripWithReadSide 写侧落盘后，读侧（List/ReadPage）必须能取回
// 同一份内容——写侧与读侧的落点判据同源，不是两套各拼各的。
func TestSaveRoundTripWithReadSide(t *testing.T) {
	root := t.TempDir()
	const body = "溢出的中段原文：内容甲乙丙"

	n, err := Save(root, "s1", "x-spill.txt", strings.NewReader(body))
	if err != nil {
		t.Fatalf("落盘失败: %v", err)
	}
	if n != int64(len(body)) {
		t.Fatalf("写入字节数不符: %d（want %d）", n, len(body))
	}

	// 落点即 <root>/<sessionID>/<name>。
	p := filepath.Join(root, "s1", "x-spill.txt")
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("落盘文件不存在（%s）: %v", p, err)
	}
	if string(got) != body {
		t.Fatalf("落盘内容不符: %q", got)
	}

	// 读侧取回同一份内容。
	pg, err := ReadPage(root, "s1", "x-spill.txt", 0, 0)
	if err != nil || pg.Content != body {
		t.Fatalf("读侧取回不符: %+v err=%v", pg, err)
	}
	items, err := List(root, "s1")
	if err != nil || len(items) != 1 || items[0].Name != "x-spill.txt" {
		t.Fatalf("清单不符: %+v err=%v", items, err)
	}
	if items[0].Bytes != int64(len(body)) {
		t.Fatalf("清单字节数不符: %+v", items[0])
	}
}

// TestSaveOverwritesExisting 同名再落盘覆盖写（O_TRUNC）——重试/重跑时
// 不应把两段内容拼在一起。
func TestSaveOverwritesExisting(t *testing.T) {
	root := t.TempDir()
	if _, err := Save(root, "s1", "x-spill.txt", strings.NewReader("第一版内容")); err != nil {
		t.Fatalf("首次落盘失败: %v", err)
	}
	if _, err := Save(root, "s1", "x-spill.txt", strings.NewReader("第二版")); err != nil {
		t.Fatalf("二次落盘失败: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(root, "s1", "x-spill.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "第二版" {
		t.Fatalf("应覆盖写，得到 %q", got)
	}
}

// TestSaveRejectsIllegalName 非法名拒收：判据与读侧定位符净化同一份
// （pathx.IsSafeFileName），拒收时不得在盘上留下任何文件。
func TestSaveRejectsIllegalName(t *testing.T) {
	bad := []struct{ name, why string }{
		{"", "空名"},
		{".", "当前目录点段"},
		{"..", "父目录点段"},
		{"a/b.txt", "含分隔符"},
		{"a\\b.txt", "含反斜杠"},
		{"/abs.txt", "绝对路径"},
		{"C:foo.txt", "Windows 盘符相对路径"},
	}
	for _, c := range bad {
		root := t.TempDir()
		_, err := Save(root, "s1", c.name, strings.NewReader("x"))
		if err == nil {
			t.Fatalf("%s（%q）应被拒收", c.why, c.name)
		}
		if !errors.Is(err, ErrBadName) {
			t.Fatalf("%s（%q）应判为 ErrBadName，得到 %v", c.why, c.name, err)
		}
		// 拒收时不得落盘。
		if ents, _ := os.ReadDir(filepath.Join(root, "s1")); len(ents) != 0 {
			t.Fatalf("%s（%q）被拒后不应留下文件", c.why, c.name)
		}
	}
}

// TestSaveRejectsIllegalSessionOrRoot 会话标识与根目录的判据同读侧：
// 根目录为空 = spill 面未装配；会话标识非法 = 拒绝执行。
func TestSaveRejectsIllegalSessionOrRoot(t *testing.T) {
	root := t.TempDir()
	for _, sess := range []string{"", "..", ".", "../..", "a/../.."} {
		if _, err := Save(root, sess, "x-spill.txt", strings.NewReader("x")); err == nil {
			t.Fatalf("会话标识 %q 应被拒收", sess)
		}
	}
	if _, err := Save("", "s1", "x-spill.txt", strings.NewReader("x")); err == nil {
		t.Fatal("空根目录应被拒收")
	}
	if _, err := Save(root, "s1", "x-spill.txt", nil); err == nil {
		t.Fatal("空读入器应被拒收")
	}
}

// TestSaveErrorCarriesPath 落盘失败时错误上下文必须带落盘路径——宿主要能
// 直接定位到出问题的那个文件/目录，而不是只拿到一句「创建失败」。
func TestSaveErrorCarriesPath(t *testing.T) {
	root := t.TempDir()
	// 让会话目录的位置被一个**普通文件**占住 ⇒ MkdirAll 必然失败。
	blocked := filepath.Join(root, "s1")
	if err := os.WriteFile(blocked, []byte("占位"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Save(root, "s1", "x-spill.txt", strings.NewReader("x"))
	if err == nil {
		t.Fatal("会话目录被普通文件占住时落盘应失败")
	}
	if !strings.Contains(err.Error(), blocked) {
		t.Fatalf("错误上下文应含落盘路径 %q，得到 %v", blocked, err)
	}
}

// TestValidateName 文件名判据器：合法返回 nil，非法返回 ErrBadName
// （与 sanitizeName 同判据——公开面与内部实现不得漂移）。
func TestValidateName(t *testing.T) {
	ok := []string{"x-spill.txt", "1760000000000000000-spill.txt", "a.txt", "a_b-c.1", "_x"}
	for _, n := range ok {
		if err := ValidateName(n); err != nil {
			t.Fatalf("合法名 %q 应通过，得到 %v", n, err)
		}
	}
	bad := []string{"", ".", "..", "a/b.txt", "a\\b.txt", "/abs.txt", "C:foo.txt"}
	for _, n := range bad {
		err := ValidateName(n)
		if err == nil {
			t.Fatalf("非法名 %q 应被拒收", n)
		}
		if !errors.Is(err, ErrBadName) {
			t.Fatalf("非法名 %q 应判为 ErrBadName，得到 %v", n, err)
		}
	}
}

// TestSessionDirExport 会话目录判据器：落点拼装 + 非法会话标识拒收。
func TestSessionDirExport(t *testing.T) {
	root := t.TempDir()
	dir, err := SessionDir(root, "s1")
	if err != nil {
		t.Fatalf("合法会话标识应通过: %v", err)
	}
	if dir != filepath.Join(root, "s1") {
		t.Fatalf("会话目录拼装不符: %q", dir)
	}
	for _, sess := range []string{"", "..", ".", "../.."} {
		if _, err := SessionDir(root, sess); err == nil {
			t.Fatalf("会话标识 %q 应被拒收", sess)
		}
	}
	if _, err := SessionDir("", "s1"); err == nil {
		t.Fatal("空根目录应被拒收")
	}
}
