package reportutil

import "testing"

// Fingerprint/NormalizeComment 的语义最小对（textx#170）。
//
// 失效形态：NormalizeComment 无差别剥除全部标点/符号，把仅差一个语义载体
// 符号的评语对（> vs >=、== vs !=、&& vs ||、+1 vs -1）折叠成同一指纹——
// 「同一指纹跨轮次即同一问题」的契约被反向击穿：语义相反的问题被判成同一问题。
func TestFingerprintDistinguishesSemanticMinimalPairs(t *testing.T) {
	pairs := []struct {
		name string
		a, b string
	}{
		{"gt_vs_ge", "边界检查应使用 > 而不是 >=", "边界检查应使用 >= 而不是 >"},
		{"eq_vs_ne", "这里应使用 == 比较", "这里应使用 != 比较"},
		{"and_vs_or", "两个条件用 && 连接", "两个条件用 || 连接"},
		{"plus_vs_minus", "索引偏移 +1", "索引偏移 -1"},
		{"lt_vs_le", "上限用 < 判定", "上限用 <= 判定"},
	}
	for _, tc := range pairs {
		t.Run(tc.name, func(t *testing.T) {
			if na, nb := NormalizeComment(tc.a), NormalizeComment(tc.b); na == nb {
				t.Fatalf("语义相异评语归一后同形: %q", na)
			}
			if fa, fb := Fingerprint("x.go", tc.a), Fingerprint("x.go", tc.b); fa == fb {
				t.Fatalf("语义相异评语撞成同一指纹: %s", fa)
			}
		})
	}
}

func TestNormalizeCommentKeepsPunctuationInsensitive(t *testing.T) {
	// 非语义载体的标点/空白仍不进入指纹（既有契约不回退）。
	if NormalizeComment("未处理错误返回值！") != NormalizeComment("未处理错误返回值") {
		t.Fatal("非语义标点不应影响归一化")
	}
	if NormalizeComment("a >= b") != NormalizeComment("A>=B") {
		t.Fatal("空白与大小写不应影响归一化，运算符两侧同形应相等")
	}
	if got := NormalizeComment("应使用 >="); got != "应使用>=" {
		t.Fatalf("运算符应保留进规范化产物: %q", got)
	}
}
