package textutil

import (
	"strings"
	"unicode/utf8"
)

// 缺省分片参数（ChunkLines 的 target/hard 缺省值）——导出成常量，让调用方
// 能引用「与缺省一致」的语义，不必抄字面量（textx#129）。
//
// 两者的关系：target 是多行凑片的目标上限（rune），hard 是单行的硬切上限；
// 每片长度上界 = max(target, hard)（单行档可达 hard）。
const (
	// DefaultChunkTarget 缺省凑片目标上限（rune）。
	DefaultChunkTarget = 160

	// DefaultChunkHard 缺省单行硬切上限（rune）。
	DefaultChunkHard = 400
)

// ChunkLines 按行边界把文本切成增量片（textx#87 钉真实上界，三处声明同源）：
//   - 多行凑片不跨行且 ≤ target（rune）——markdown 表格/列表行保持完整，中途渲染不碎；
//   - 单行（含行尾换行）长度 ∈ (target, hard] 时整行独立成片、仍不跨行，故该档片长
//     可到 hard；超过 hard 的单行在 hard 处硬切（base64/长 URL 不设上限会把节奏拖成
//     整行卡顿）。
//
// ⇒ 每片 ≤ max(target, hard)：恰为 target 的单行带换行即 target+1，归单行档。
// 需要严格 ≤ R 的消费方传 target=hard=R（两档上界合一）。SplitAfter 语义保留行尾
// 换行——join(所有片) 严格等于原文（消费方按序归并即得全文，无需分隔符约定）。
//
// target/hard<=0 取缺省（DefaultChunkTarget / DefaultChunkHard）。
//
// **空白文本返回 nil**（TrimSpace 后为空）：此时片集合为空，上面的往返契约
// **不适用**——join(所有片)==""≠原文。这不是「丢内容」而是「无内容可切」的
// 显式表达：空白文本没有可分的行，消费方按序归并得到空串即等于「没有可显示的
// 内容」（textx#129：文档与行为对齐，行为不变）。
func ChunkLines(s string, target, hard int) []string {
	if target <= 0 {
		target = DefaultChunkTarget
	}
	if hard <= 0 {
		hard = DefaultChunkHard
	}
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var chunks []string
	var buf []rune
	flush := func() {
		if len(buf) > 0 {
			chunks = append(chunks, string(buf))
			buf = buf[:0]
		}
	}
	for _, line := range strings.SplitAfter(s, "\n") {
		runes := []rune(line)
		for len(runes) > hard {
			flush()
			chunks = append(chunks, string(runes[:hard]))
			runes = runes[hard:]
		}
		if len(buf)+len(runes) > target {
			flush()
		}
		buf = append(buf, runes...)
	}
	flush()
	return chunks
}

// ClampRuneBoundary 把字节下标 n 回退到所在 UTF-8 字符的起始边界（切点落进
// 多字节字符中间时会产生非法 UTF-8——头尾切分场景先经此钳制）。n>=len(s)
// 返回 len(s)；n<=0 返回 0。
func ClampRuneBoundary(s string, n int) int {
	if n >= len(s) {
		return len(s)
	}
	if n <= 0 {
		return 0
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return n
}

// ClampRuneBoundaryForward 把字节下标 n 前进到所在 UTF-8 字符的起始边界
// （切点落进多字节字符中间时会产生非法 UTF-8——向前切分的场景先经此钳制）。
//
// 它是 ClampRuneBoundary 的**前向对偶**：回退向把切点拉到**上一个**字符的起点
// （被跨过的字符整字符归前一段），前向向把切点推到**下一个**字符的起点
// （被跨过的字符整字符归后一段）。两向的差别只在「被跨过的字符归谁」，
// 判据本身同源：切点必须落在 rune 起点上。
//
// n>=len(s) 返回 len(s)；n<=0 返回 0；n 恰在字符起点时不动。
// 尾部是坏 UTF-8（连续续字节）时前进到 len(s)——如实带出，不假装切点合法。
func ClampRuneBoundaryForward(s string, n int) int {
	if n >= len(s) {
		return len(s)
	}
	if n <= 0 {
		return 0
	}
	for n < len(s) && !utf8.RuneStart(s[n]) {
		n++
	}
	return n
}
