package budget

import (
	"context"
	"errors"
	"testing"
)

// Apply 的归档 / 摘要接口参数为 typed-nil（接口非 nil、持有 nil 指针）时
// 按「未装配」返回 ErrNotWired，不得在 nil 接收者方法上 panic。
func TestApplyRejectsTypedNilDeps(t *testing.T) {
	p, err := BuildPlan(PlanInput{Items: 10, KeepTail: 4, ItemTokens: 10})
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	leading := make([]Item, p.SummarizeItems)
	tail := make([]Item, p.KeepTailItems)

	var nilArc *fakeArchive
	if _, err := Apply(context.Background(), p, leading, tail, nilArc, &fakeSummarizer{}); !errors.Is(err, ErrNotWired) {
		t.Fatalf("typed-nil Archive 应报 ErrNotWired，实得 %v", err)
	}
	var nilSum *fakeSummarizer
	if _, err := Apply(context.Background(), p, leading, tail, &fakeArchive{}, nilSum); !errors.Is(err, ErrNotWired) {
		t.Fatalf("typed-nil Summarizer 应报 ErrNotWired，实得 %v", err)
	}
}
