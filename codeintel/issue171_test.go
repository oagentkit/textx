package codeintel

import (
	"path/filepath"
	"testing"
)

// 查询面返回快照（textx#171）。
//
// 失效形态：Index.Definitions / PolyDefinitions 直接返回内部 map 的切片值，
// 调用方对「只读查询」返回值原地改写即改写索引内部状态（此后 References /
// TouchedByLines / PolyDefinitions 等查询输出被静默污染）。本文件钉住：改写
// 返回值不影响索引及其余查询。
func TestDefinitionsReturnsSnapshot(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "probe.go"), "package p\n\nfunc Foo() {}\n")
	idx, err := NewIndex(dir, 100)
	if err != nil {
		t.Fatal(err)
	}
	defs := idx.Definitions("Foo")
	if len(defs) != 1 || defs[0].File != "probe.go" {
		t.Fatalf("前置：应查到 probe.go 的 Foo: %+v", defs)
	}
	// 调用方就地改写返回值（排序/截断/改字段的常见形态）。
	defs[0].File = "corrupted.go"
	defs[0].Line = 0
	defs[0].Name = "corrupted"
	// 再查：内部表必须是原值。
	again := idx.Definitions("Foo")
	if len(again) != 1 || again[0].File != "probe.go" || again[0].Name != "Foo" || again[0].Line == 0 {
		t.Fatalf("改写返回值污染了索引内部状态: %+v", again)
	}
	// 依赖 defs 的其余查询同样不受影响。
	if hits := idx.TouchedByLines("probe.go", 1, 100); len(hits) != 1 {
		t.Fatalf("TouchedByLines 应仍命中 1 个符号，得到 %d", len(hits))
	}
}

func TestPolyDefinitionsReturnsSnapshot(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "app.js"), "function handler(req) { return req; }\n")
	idx, err := NewIndex(dir, 100)
	if err != nil {
		t.Fatal(err)
	}
	defs := idx.PolyDefinitions("handler")
	if len(defs) != 1 || defs[0].File != "app.js" {
		t.Fatalf("前置：应查到 app.js 的 handler: %+v", defs)
	}
	defs[0].Name = "corrupted"
	defs[0].File = "corrupted.js"
	defs[0].Line = 0
	again := idx.PolyDefinitions("handler")
	if len(again) != 1 || again[0].Name != "handler" || again[0].File != "app.js" || again[0].Line == 0 {
		t.Fatalf("改写返回值污染了索引内部状态: %+v", again)
	}
}
