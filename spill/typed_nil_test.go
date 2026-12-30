package spill

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Save 的「存档内容读入器为空」守卫必须覆盖 typed-nil（接口非 nil、持有 nil
// 指针），与无类型 nil 同口径（textx#178）：裸 r == nil 会放行 (*bytes.Reader)(nil)，
// 建目录建文件成功后 io.Copy 在读取点 nil 解引用 panic——调用方拿到进程级 panic
// 而非显式报错，盘上还留下已建的会话目录与 0 字节残文件。
func TestSaveRejectsTypedNilReader(t *testing.T) {
	const emptyReaderMsg = "存档内容读入器为空"
	cases := []struct {
		name string
		r    io.Reader
	}{
		{"无类型 nil", nil},
		{"(*bytes.Reader)(nil) typed-nil", (*bytes.Reader)(nil)},
		{"(*bytes.Buffer)(nil) typed-nil", (*bytes.Buffer)(nil)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			var (
				n   int64
				err error
			)
			func() {
				defer func() {
					if rec := recover(); rec != nil {
						t.Fatalf("拒收不得 panic：%v", rec)
					}
				}()
				n, err = Save(root, "s1", "x-spill.txt", c.r)
			}()
			if err == nil {
				t.Fatalf("空读入器应被拒收，实得 n=%d err=nil", n)
			}
			if err.Error() != emptyReaderMsg {
				t.Fatalf("拒收文案应与无类型 nil 同口径 %q，实得 %v", emptyReaderMsg, err)
			}
			if n != 0 {
				t.Fatalf("拒收时写入字节数应为 0，实得 %d", n)
			}
			// 防半成品落盘：拒收时不得创建会话目录或残留空文件。
			if _, statErr := os.Stat(filepath.Join(root, "s1")); !os.IsNotExist(statErr) {
				t.Fatalf("拒收后不应留下会话目录（stat err=%v）", statErr)
			}
			if ents, rerr := os.ReadDir(root); rerr != nil || len(ents) != 0 {
				t.Fatalf("拒收后根目录不应有残留，ents=%v err=%v", ents, rerr)
			}
		})
	}
}

// 正向对照：非 nil 的具体 reader 指针仍正常落盘，守卫不误伤。
func TestSaveAcceptsConcreteReaderPointer(t *testing.T) {
	root := t.TempDir()
	const body = "具体 reader 指针照常落盘"
	n, err := Save(root, "s1", "x-spill.txt", bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatalf("具体 reader 指针应正常落盘: %v", err)
	}
	if n != int64(len(body)) {
		t.Fatalf("写入字节数不符: %d（want %d）", n, len(body))
	}
}
