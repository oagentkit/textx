package offload

import (
	"strings"
	"testing"
)

// Blob.Ext 为空时按文档契约用 ExtForMimeType(b.MimeType) 推导扩展名：
// 只填 MimeType 的调用方必须能正常外置，而不是 ErrBadExt 整批不外置。
func TestApplyDerivesExtFromMimeType(t *testing.T) {
	st := newStore()
	rep := Apply(Request{
		Blobs: []Blob{
			{Kind: "image", MimeType: "image/png", Data: make([]byte, MinBytes+1)},
			{Kind: "blob", MimeType: "application/x-unknown-type", Data: make([]byte, MinBytes+1)},
		},
		State: NewState(),
		Store: st,
	})
	if rep.Stored != 2 {
		t.Fatalf("应全部落盘 Stored=2，实得 %+v", rep)
	}
	if !strings.HasSuffix(rep.Items[0].Path, ".png") {
		t.Errorf("image/png 应推导 .png，实得 path=%q", rep.Items[0].Path)
	}
	if !strings.HasSuffix(rep.Items[1].Path, FallbackExt) {
		t.Errorf("未知类型应回落 %s，实得 path=%q", FallbackExt, rep.Items[1].Path)
	}
	for _, it := range rep.Items {
		if it.Reason != "" {
			t.Errorf("不应有条目级失败 Reason=%q", it.Reason)
		}
		if !it.Offloaded || it.Replaced {
			t.Errorf("首轮应落盘且不替换：%+v", it)
		}
	}
}
