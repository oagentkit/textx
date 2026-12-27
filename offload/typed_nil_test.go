package offload

import "testing"

// Request.Store 为 typed-nil（接口非 nil、持有 nil 指针）时与未装配同口径：
// 条目保持内联、Reason=ErrNoStore，不得在 Store.Put 上 nil 解引用 panic。
func TestApplyTypedNilStoreKeepsInline(t *testing.T) {
	var st *fakeStore
	req := Request{
		Blobs: []Blob{{Kind: "blob", Data: make([]byte, MinBytes+1)}},
		State: NewState(),
		Store: st,
	}
	rep := Apply(req)
	if len(rep.Items) != 1 {
		t.Fatalf("应有 1 条结果，实得 %d", len(rep.Items))
	}
	it := rep.Items[0]
	if it.Replaced || it.Offloaded {
		t.Fatalf("typed-nil Store 不得外置/替换：%+v", it)
	}
	if it.Reason != ErrNoStore.Error() {
		t.Fatalf("Reason 应为 ErrNoStore，实得 %q", it.Reason)
	}
	if rep.Stored != 0 || rep.Inline != 1 {
		t.Fatalf("计数应 Stored=0 Inline=1，实得 %+v", rep)
	}
}
