// 采样聚簇：best-of-N 确定性聚合原语。
//
// 同一任务对同一输入跑 N 次（best-of-N），「多份采样相互复现」是确定性的
// 可信度信号——按调用方提供的签名通道与等价判定把 N 份输出聚簇计数，
// 不引入任何模型判断（与「裁决不走 LLM」的确定性纪律兼容）。
//
// 典型用法：审查/生成类 agent 对高危输入 opt-in N 采样，聚簇后 Count≥2 的
// 簇升级呈现权重、孤立单现的低权重条目标注降权提示；全部簇保留（漏报防线）。
// Fingerprint/NormalizeComment 提供「file+规范化文本」精确指纹通道的 canonical
// 实现（v0.10.9 自 severity 迁入——指纹是聚簇签名的自然组成部分）。
package reportutil

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Fingerprint 精确指纹：规范化评论文本哈希 + file（SHA256 前 16 字节 hex）。
// 行号不入指纹；同一指纹跨轮次即「同一问题」。常用作 Aggregate 的签名通道。
// 规范化保留承载语义的比较/逻辑运算符（> vs >=、== vs !=、&& vs || 等，见
// NormalizeComment）——仅差一个语义载体符号的评语不会折叠成同一指纹。
func Fingerprint(file, comment string) string {
	sum := sha256.Sum256([]byte(file + "\x1f" + NormalizeComment(comment)))
	return hex.EncodeToString(sum[:16])
}

// NormalizeComment 规范化：全小写、去所有空白与标点/符号差异，
// 但**比较/逻辑运算符等语义载体保留进产物**（textx#170）。
//
// 无差别剥除标点/符号会把语义不同甚至相反的评语折叠成同一指纹：
//   - 多字符运算符原样保留：== != >= <= && ||
//   - 单字符比较运算符保留：> <（剥掉会让 "应使用 >" 与 "应使用 >=" 同形）
//   - 紧贴数字的正负号保留：+1 / -1（其余位置的 +/- 照旧剥除）
//
// 其余标点/符号/空白维持剥除："未处理错误返回值！" 与 "未处理错误返回值" 仍同形。
func NormalizeComment(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if i+1 < len(s) {
			switch s[i : i+2] {
			case "==", "!=", ">=", "<=", "&&", "||":
				b.WriteString(s[i : i+2])
				i += 2
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		isSignedDigit := (r == '+' || r == '-') && i+size < len(s) && s[i+size] >= '0' && s[i+size] <= '9'
		if r == '>' || r == '<' || isSignedDigit {
			b.WriteRune(r)
			i += size
			continue
		}
		if !unicode.IsSpace(r) && !unicode.IsPunct(r) && !unicode.IsSymbol(r) {
			b.WriteRune(r)
		}
		i += size
	}
	return b.String()
}

// Group 一簇相互等价的采样结果。
type Group[T any] struct {
	// Representative 首见条目（稳定性依赖输入有序——按采样序传入）。
	Representative T
	// Items 命中本簇的全部条目（含 Representative，按首见序）。
	Items []T
	// Signature 首见条目的签名通道集（可观测/对账用；归属判定以 eq 为准）。
	Signature []string
	// Count = len(Items)（冗余字段，便于不取 Items 的调用方）。
	Count int
}

// Aggregate 把采样输出聚簇。
//
//   - signature：条目的签名通道集（每通道作 O(1) 快速匹配的 map 键，如
//     「精确指纹」「file+规范化文本」双通道）。通道只是快速定位，最终归属
//     以 eq 为准：任一通道命中既有簇且 eq 判定等价 → 并入；
//   - eq(a, b)：a（既有簇代表）与 b 是否为同一问题。实现应只对比代表：
//     本包语义是「与某个既有簇的代表等价才并入」，不做链式传递（保守，
//     防止漂移链把不同问题串成一簇）。签名命中但 eq 不等价时，先试**共享
//     该通道的其余簇**，再试其余通道；全部未命中则自成新簇。
//
// 输入按采样序传入；输出簇按首见序排列。
func Aggregate[T any](items []T, signature func(T) []string, eq func(a, b T) bool) []Group[T] {
	var out []Group[T]
	var groups []*Group[T]
	// 一个通道可以关联**多个**簇（textx#34）：早先只存首见簇，于是
	// 「A、B、C 共享通道 x，eq(A,B)=false 而 eq(B,C)=true」时 B 建的新簇拿不到
	// 通道注册，C 撞上 A 的簇、eq 不过便自成第三簇——B/C 明明相互等价却永远
	// 分居两簇，Count 各为 1，多份采样相互复现的信号被静默拆散。
	byChannel := map[string][]*Group[T]{}
	for _, item := range items {
		// 签名每 item 只算一次（匹配轮与建簇轮共用）——签名函数可能昂贵或非纯，
		// 两次调用可能返回不同通道集导致注册与匹配不一致
		channels := signature(item)
		joined := false
		for _, ch := range channels {
			for _, g := range byChannel[ch] {
				if !eq(g.Representative, item) {
					continue // 签名命中但不等价（如行号不相容）→ 试同通道的下一簇
				}
				g.Items = append(g.Items, item)
				g.Count++
				joined = true
				break
			}
			if joined {
				break
			}
		}
		if joined {
			continue
		}
		g := &Group[T]{Representative: item, Signature: channels, Items: []T{item}, Count: 1}
		groups = append(groups, g)
		seen := map[string]bool{}
		for _, ch := range channels {
			// 每个新簇都在自己的通道下登记（不再只让首见者占位）——
			// 后到者才能被找到，这正是聚合的本意。
			if seen[ch] {
				continue // 签名里重复的通道只登记一次
			}
			seen[ch] = true
			byChannel[ch] = append(byChannel[ch], g)
		}
	}
	for _, g := range groups {
		out = append(out, *g)
	}
	return out
}
