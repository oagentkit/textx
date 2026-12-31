// Package diffx unified diff 解析纯函数（收编自 argus internal/context
// diffprep 与 runner/inject，v0.10.35）：按 "diff --git" 切分多文件 diff、
// 提取目标路径、提取 hunk 新行区间。纯函数、零依赖、不改输入。
//
// 边界：解析面只覆盖 git 风格 unified diff 的结构性标记（+++ / @@ 行），
// 不做语义级 diff（那是 go-git-platform diff 侧的领域）；路径以 +++ b/<path>
// 为准（新增/修改），删除文件回退 --- a/<path>。
//
// v0.12.0 解析强化：quoted path（`+++ b/"a b.go"`，git 对含空格/特殊字符
// 路径的 C 风格转义——去引号并反转义）、--no-prefix 形态（`+++ <path>` 无
// b/ 侧前缀，diff.noprefix 配置用户常见）、CRLF 残留剥除，三形态统一收口在
// headerPath。DiffPath 的识别止于首个 @@（hunk 体内容行不参与——正文
// `++ b/foo` 加行后即 `+++ b/foo` 的歧义形态在单块路径提取上根除）；
// HunkLines 同样状态机化（textx#183）：按 @@ 头声明的行数消费 hunk 体内容行，
// 体内 `--- …`/`+++ …` 内容行（删除 `-- ` 注释、新增 `++ ` 开头行）不再被当
// 文件头。行计数耗尽或不可用时回退宽松识别（兼容无 diff --git 分隔的拼接/
// 截断形态——真实消费方送来的常是这种），此时仅当 `---`/`+++` 行后紧跟结构性
// 行（@@ 头 / diff --git / 文本结束）才按文件头处理（textx#31 的截断头形态）。
package diffx

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// sep 多文件 diff 的文件块分隔前缀。
const sep = "diff --git "

// SplitUnifiedDiff 将拼接的 unified diff 按文件路径切分为 map[path]完整块
// （块保留 "diff --git " 前缀，与常见存储/展示形态一致）。无路径的块忽略；
// 空输入返回空 map。同路径多块（merge/拆分提交）后者覆盖——需要保序保重复
// 用 SplitChunks。
func SplitUnifiedDiff(raw string) map[string]string {
	result := make(map[string]string)
	if raw == "" {
		return result
	}
	chunks := SplitChunks(raw)
	for _, chunk := range chunks {
		if path := DiffPath(chunk); path != "" {
			result[path] = chunk
		}
	}
	return result
}

// SplitChunks 按 "\ndiff --git " 切块，返回保序块列表（每块补回前缀；首块
// 容忍缺失前缀，空 preamble 跳过）。需要顺序语义（同路径块后者覆盖等确定性
// 行为）的调用方用它；只需 path→块 映射时用 SplitUnifiedDiff。
func SplitChunks(raw string) []string {
	chunks := strings.Split(raw, "\n"+sep)
	out := make([]string, 0, len(chunks))
	for i, chunk := range chunks {
		switch {
		case i == 0 && strings.HasPrefix(chunk, sep):
			// 已有前缀，保留原样
		case i == 0 && strings.TrimSpace(chunk) == "":
			continue // 空 preamble
		case i == 0:
			chunk = sep + chunk // 无前缀（罕见），补回
		default:
			chunk = sep + chunk
		}
		out = append(out, chunk)
	}
	return out
}

// DiffPath 从单文件 diff 块提取目标路径（+++ b/<path>，删除文件回退
// --- a/<path>；行尾制表符附加信息剥除，/dev/null 不是目标）。
// 识别止于**首个 @@**（v0.12.0）：hunk 体内容行不参与——正文 `++ b/x` 加行
// 后即 `+++ b/x` 的歧义形态在单块路径提取上根除。
func DiffPath(chunk string) string {
	var minus, plus string
	for _, line := range strings.Split(chunk, "\n") {
		if strings.HasPrefix(line, "@@") {
			break // 头区结束：hunk 体内容行不参与文件头识别
		}
		if p, ok := headerPath(line, "+++ "); ok {
			plus = p
		} else if p, ok := headerPath(line, "--- "); ok {
			minus = p
		}
		// /dev/null 的 +++ 不是可用目标（删除文件形态）——继续扫 --- 侧
		if plus != "" && plus != "/dev/null" {
			break
		}
	}
	if plus != "" && plus != "/dev/null" {
		return plus
	}
	if minus != "/dev/null" {
		return minus
	}
	return ""
}

// headerPath 解析 +++ / --- 文件头行：剥 b/ a/ 侧前缀（--no-prefix 裸路径
// 原样通过）、quoted path（"…"，C 风格转义）、行尾 \t 附加信息与 \r 残留。
// prefix 为 "+++ "（侧前缀 b/）或 "--- "（侧前缀 a/）；ok=false 表示非该类头行。
func headerPath(line, prefix string) (string, bool) {
	if !strings.HasPrefix(line, prefix) {
		return "", false
	}
	p := stripTab(strings.TrimPrefix(line, prefix))
	side := "b/"
	if prefix == "--- " {
		side = "a/"
	}
	// quoted path 有两种形态，剥前缀与 unquote 的**先后**必须分别对待
	// （textx#35——原先只有「先剥前缀再查引号」一个顺序，真实 git 输出永不命中）：
	//
	//  1. git 实际输出的 quote_two 形态：**侧前缀与路径整体**加引号，
	//     `+++ "b/a\"b.go"`。此时前缀在引号**内**⇒ 必须先 unquote 再剥，
	//     否则 TrimPrefix("b/") 撞上首字符 `"` 不命中，b/ 跟着留在结果里。
	//     core.quotepath 出厂为 true ⇒ 任何非 ASCII 文件名都是这个形态
	//     （`+++ "b/\346\226\207\344\273\266.go"`），不是边角情况。
	//  2. 前缀在引号外的形态（`+++ b/"a b.go"`）：v0.12.0 注释按此假设写的实现，
	//     真实 git 不产生它，但既有行为有覆盖 ⇒ 保留（先剥前缀再 unquote）。
	//
	// 两种形态都要支持，故不是简单调换顺序，而是两侧各判一次。
	if isQuoted(p) {
		return strings.TrimPrefix(unquoteC(p[1:len(p)-1]), side), true
	}
	if q := strings.TrimPrefix(p, side); isQuoted(q) {
		// 无侧前缀 = --no-prefix 形态，TrimPrefix 是 no-op，下面同样是纯 unquote
		return unquoteC(q[1 : len(q)-1]), true
	}
	return strings.TrimPrefix(p, side), true
}

// isQuoted 报告 p 是否是整体加引号的 git quoted path（"…"，至少两个字符）。
func isQuoted(p string) bool {
	return len(p) >= 2 && strings.HasPrefix(p, `"`) && strings.HasSuffix(p, `"`)
}

// unquoteC 反转义 git quoted path 的 C 风格转义：git quote_two 的字母转义全集
// `\a`(0x07) `\b`(0x08) `\n` `\r` `\t` `\v`(0x0B) `\f`(0x0C) `\"` `\\` 与
// `\八进制`（textx#154：此前缺 \a \b \f \v \r，控制字符文件名落进 default 分支
// 被保留成字面「反斜杠+字母」，与真实仓库路径不相等 ⇒ 下游按路径查 map 静默落空）。
// 无法识别的转义序列原样保留（保守——路径宁可带残渣不可静默丢字符）。
func unquoteC(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'a':
			b.WriteByte('\a') // 0x07 BEL
		case 'b':
			b.WriteByte('\b') // 0x08 BS
		case 'f':
			b.WriteByte('\f') // 0x0C FF
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'v':
			b.WriteByte('\v') // 0x0B VT
		case '"', '\\':
			b.WriteByte(s[i])
		default:
			// \八进制（最多三位）
			if s[i] >= '0' && s[i] <= '7' && i+2 < len(s) &&
				s[i+1] >= '0' && s[i+1] <= '7' && s[i+2] >= '0' && s[i+2] <= '7' {
				n := int(s[i]-'0')<<6 | int(s[i+1]-'0')<<3 | int(s[i+2]-'0')
				if n < 256 {
					b.WriteByte(byte(n))
					i += 2
					continue
				}
			}
			b.WriteByte('\\')
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// stripTab 剥路径尾部制表符附加信息与 CRLF 残留。
func stripTab(p string) string {
	if i := strings.IndexByte(p, '\t'); i >= 0 {
		p = p[:i]
	}
	// CRLF diff（Windows 编辑器/Web 面板搬运常态）行尾 \r 残留会进路径，
	// map 查询按真实仓库路径必落空=整块静默丢失（第八轮审计）
	return strings.TrimSuffix(p, "\r")
}

// hunkRe unified diff hunk 头：@@ -oldStart,oldLines +newStart,newLines @@。
// 捕获组：1=oldStart 2=oldLines 3=newStart 4=newLines（行数可缺省，缺省为 1）。
var hunkRe = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// hunkCount 解析 hunk 头里的行数字段；缺省（`,N` 整个省略）为 1。越界返回 error。
func hunkCount(s string) (int, error) {
	if s == "" {
		return 1, nil
	}
	return strconv.Atoi(s)
}

// structuralLine 报告 line 是否是 diff 的结构性行（hunk 头 / 下一文件块起点）：
// 真正的文件头只会紧挨着结构性行或文本结束，hunk 体内容行之后跟的是普通行。
func structuralLine(line string) bool {
	return strings.HasPrefix(line, "@@") || strings.HasPrefix(line, "diff --git ")
}

// headerAt 报告 lines[i] 是否应按文件头（`--- `/`+++ `）处理（仅在 hunk 体行数
// 未耗尽时用于区分内容行与截断/拼接的文件头，textx#183 / #31）：行本身是头形态，
// 且紧随其后（`---` 与 `+++` 成对时看 `+++` 之后）是结构性行或文本结束。
func headerAt(lines []string, i int) bool {
	line := lines[i]
	_, isMinus := headerPath(line, "--- ")
	_, isPlus := headerPath(line, "+++ ")
	if !isMinus && !isPlus {
		return false
	}
	next := i + 1
	if next >= len(lines) || structuralLine(lines[next]) {
		return true
	}
	return isMinus && strings.HasPrefix(lines[next], "+++ ") &&
		(next+1 >= len(lines) || structuralLine(lines[next+1]))
}

// LineRange 新文件侧行区间（闭区间）；[2]int 别名——嵌入方既有签名零改动。
type LineRange = [2]int

// HunkLines 从 diff 文本提取每个文件的新行区间（闭区间 [start,end]）。
// 纯删除块（新增行数 0）不计；@@ 行前的 +++ 头决定归属文件。
//
// 状态机（textx#183）：解析 `@@ -o[,n] +s[,m] @@` 时记录 hunk 体剩余内容行数
// （旧侧 + 新侧），处于 hunk 体内时只消费内容行，不把 `--- `/`+++ ` 当文件头
// ——删除行内容以 `-- ` 开头（diff 行 `--- …`，如 SQL/Lua 注释）或新增行内容
// 以 `++ ` 开头（diff 行 `+++ …`）时，后续 hunk 的归属既不被清零也不被改写成
// 伪造路径。`@@` 行始终识别，`diff --git ` 行始终重置归属。
//
// 头区（hunk 体之外）、行计数耗尽或不可用（越界/损坏）时按宽松规则识别文件头：
// 仅当 `--- `/`+++ ` 行后紧跟结构性行（`@@` / `diff --git` / 文本结束；`---`
// 与 `+++` 成对时看 `+++` 之后）才认定——兼容无 diff --git 分隔的拼接与截断
// 形态（textx#31），同时挡住内容行歧义。hunk 体的 `\ No newline at end of
// file` 标记行不占行数。
func HunkLines(diffText string) map[string][]LineRange {
	out := map[string][]LineRange{}
	curFile := ""
	inHunk := false // 是否处于某个 hunk 体（行计数未耗尽）
	remain := 0     // hunk 体剩余内容行数（旧侧 + 新侧）
	lines := strings.Split(diffText, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "diff --git ") {
			curFile, inHunk, remain = "", false, 0
			continue
		}
		if strings.HasPrefix(line, "@@") {
			m := hunkRe.FindStringSubmatch(line)
			if m == nil {
				inHunk, remain = false, 0
				continue
			}
			oldCnt, errOld := hunkCount(m[2])
			newCnt, errNew := hunkCount(m[4])
			if errOld != nil || errNew != nil || oldCnt < 0 || newCnt < 0 ||
				oldCnt > math.MaxInt-newCnt {
				// 行数越界/损坏（`@@ -1,1 +1,99999999999999999999 @@` 等）：
				// 状态机不可用，回退宽松识别，区间照旧跳过（textx#32）。
				inHunk, remain = false, 0
			} else {
				remain = oldCnt + newCnt
				inHunk = remain > 0
			}
			if curFile == "" || errNew != nil || newCnt <= 0 {
				continue // 无归属文件 / 越界跳过（textx#32）/ 纯删除块：新文件侧无行
			}
			start, err1 := strconv.Atoi(m[3])
			if err1 != nil {
				continue
			}
			// 两个加数各自合法也可能在加法处溢出：start 与 newCnt 都在 int 范围
			// 内时，start+newCnt-1 仍可能越过 MaxInt。判据写成减法避免自己溢出。
			if newCnt-1 > math.MaxInt-start {
				continue // 区间越出 int：同样是「取错行」，一并跳过
			}
			out[curFile] = append(out[curFile], LineRange{start, start + newCnt - 1})
			continue
		}
		if inHunk && !headerAt(lines, i) {
			// hunk 体内容行：只消费行数，不参与文件头识别（textx#183）。`\ `
			// 开头的是 `\ No newline at end of file` 标记，不占 hunk 头声明的行数。
			if !strings.HasPrefix(line, `\`) {
				remain--
				if remain <= 0 {
					inHunk = false
				}
			}
			continue
		}
		// 头区 / 行计数耗尽 / 截断拼接回退：识别文件头。
		// `--- ` 头重置归属（textx#31）：截断/拼接形态下某块只剩 `--- a/other.go`
		// 头（`+++` 被截掉）时，其后的 hunk 不得归属到**上一个文件**。hunk 归属
		// 只认 `+++`，`---` 只负责把归属清空。
		if _, ok := headerPath(line, "--- "); ok {
			curFile, inHunk, remain = "", false, 0
			continue
		}
		if p, ok := headerPath(line, "+++ "); ok {
			inHunk, remain = false, 0
			if p != "/dev/null" {
				curFile = p
			}
		}
	}
	return out
}
