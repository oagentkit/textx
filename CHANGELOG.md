# textx CHANGELOG

> 本文件由 `matrix-tools/scripts/gen_changelogs.py` 从 git 历史生成，按 tag 切段、取每段内的 conventional commit 渲染。

## [v0.18.2] — 2026-12-31

### 修复(diffx)：HunkLines 状态机化——hunk 体内容行不再当文件头（textx#183）

HunkLines 逐行扫 diff 时只要行前缀是 `--- ` 就清空 curFile、是 `+++ ` 就把
curFile 改写成该伪造路径。unified diff 中被删除行写作 `-<内容>`、新增行写作
`+<内容>`，故删一行以 `-- ` 开头的内容（SQL/Lua 注释，diff 行 `--- …`）会
清空归属使后续 hunk 全部静默丢失，新增 `++ ` 开头行（diff 行 `+++ …`）会把
后续 hunk 挂到不存在的文件名下。
- hunkRe 补齐旧侧行数捕获；解析 `@@ -o[,n] +s[,m] @@` 时记录 hunk 体剩余内容
  行数（旧侧+新侧），体内内容行只消费计数、不再参与文件头识别；`\ No newline`
  标记不占行数
- `@@` 行始终识别、`diff --git ` 始终重置归属；头区/行计数耗尽或不可用（越界
  损坏，textx#32 语义不变）时回退宽松识别，且仅当 `--- `/`+++ ` 行后紧跟结构性
  行（`@@` / `diff --git` / 文本结束，成对头看 `+++` 之后）才认定文件头——保住
  textx#31 的截断头重置语义
- 函数 godoc 与包注释同步为实际实现（原「状态机化」表述与实现相反）
- 新增 diffx/hunk_content_header_test.go：SQL 注释删除行 + `++ ` 新增行混合、
  仅 `--- ` 内容行、仅 `+++ ` 内容行三种回归

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.94.4

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.94.3` | `v0.94.4` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.94.3

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.94.2` | `v0.94.3` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.18.1] — 2026-12-30

### 修复(spill)：Save 守卫补齐 typed-nil 读入器判定（textx#178）

裸 r == nil 会放行 typed-nil（如 (*bytes.Reader)(nil)）：建目录建文件
成功后 io.Copy 在读取点 nil 解引用 panic，调用方拿到进程级 panic 而非
「存档内容读入器为空」显式报错，盘上残留已建会话目录与 0 字节空文件。
- 新增 isNilReader：接口 nil 或持有 nil 指针（Pointer/Map/Slice/
  Interface/Func）同判，与 budget.isNilValue / offload.isNilStore 同口径
- 守卫在任何落盘动作（SessionDir/MkdirAll/OpenFile）之前，typed-nil
  拒收时不留目录不留文件
- 新增 spill/typed_nil_test.go：无类型 nil 与 (*bytes.Reader)(nil)、
  (*bytes.Buffer)(nil) 同文案拒收且无盘上残留；具体 reader 指针正向对照

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.94.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.94.1` | `v0.94.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.94.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.94.0` | `v0.94.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.94.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.93.2` | `v0.94.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.18.0] — 2026-12-28

### 修复(codeintel)：Definitions/PolyDefinitions 返回快照，防调用方改写污染索引

两处直接返回内部 map 的切片值，调用方对只读查询返回值原地改写即改写索引
内部状态，此后 References/TouchedByLines 等查询输出被静默污染（textx#171）。
- Definitions / PolyDefinitions 改为返回 slices.Clone 拷贝；未命中仍返回 nil
- godoc 补快照口径
- 新增 issue171_test.go：改写返回值后索引与 TouchedByLines 不受影响
Closes #171

### 修复(reportutil)：Fingerprint 规范化保留语义载体运算符

NormalizeComment 无差别剥除全部标点/符号，把仅差一个语义载体符号的评语
对（> vs >=、== vs !=、&& vs ||、+1 vs -1）折叠成同一指纹——语义相反
的问题被判成同一问题（textx#170）。
- 多字符运算符 == != >= <= && || 原样保留进规范化产物
- 单字符比较运算符 > < 保留；紧贴数字的正负号（+1/-1）保留
- 其余标点/符号/空白维持剥除，既有「标点不敏感」契约不回退
- 新增 issue170_test.go：五组语义最小对归一与指纹均不同 + 标点不敏感对照
Closes #170

### 修复(budget,offload)：typed-nil 注入面收口 + Blob.Ext 空缺按文档推导

- budget.Apply 的 Archive/Summarizer 与 offload 的 Request.Store 只判接口 == nil：
  补 isNilValue/isNilStore，typed-nil 与未装配同口径（ErrNotWired / Reason=ErrNoStore），
  不再在 nil 接收者方法上 panic（#164）。
- offload Blob.Ext 为空/空白时按 Blob.Ext 文档用 ExtForMimeType(MimeType) 推导
  （未知回落 FallbackExt）——此前直接 StorePath("") 得 ErrBadExt，只填 MimeType
  的调用方整批不外置（#165）。
Closes #164
Closes #165

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.93.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.93.1` | `v0.93.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.93.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.93.0` | `v0.93.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.93.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.92.0` | `v0.93.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.17.1] — 2026-12-27

### 修复(spill)：读侧兼容旧版落盘的非 ASCII 名存档（#160）

#153 将写侧名字字符集收窄到 [A-Za-z0-9._-] 后，读侧沿用了同一份判据，
导致 v0.16.x 已合法落盘的 CJK/带空格存档在 List 中仍列出、ReadPage 却
恒报 ErrBadName，跨升级的在途会话取不回自己的存档。
按 issue 期望第 1 条做最小根因修复：
- 新增读侧判据 readName：只守 pathx.IsSafeFileName（分隔符/点段/盘符/
  绝对路径/越界照旧拒），不要求写侧字符集；resolve/ReadPage 走 readName。
- 写侧 sanitizeName / ValidateName / Save 保持 #153 的严格字符集不变。
- List 与 ReadPage 读侧判据一致；Prune 行为不变（只补 godoc 说明）。
- 同步更新 ErrBadName/resolve/List/ReadPage/ValidateName godoc。
- 新增 legacy_name_compat_test.go 回归：旧 CJK/带空格名 List 列出且
  ReadPage 读回、ASCII 对照、危险名仍拒、写侧仍拒非字符集名；
  调整 #153 用例中「盘上不存在的读侧名字报 ErrBadName」的断言。
Closes #160

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.92.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.91.0` | `v0.92.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.91.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.90.0` | `v0.91.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.17.0] — 2026-12-26

### 修复(diffx)：unquoteC 补齐 git 的 \a \b \f \v \r 字母转义——控制字符文件名不再带残渣、map 匹配不再静默落空（#154）

## 根因
headerPath 契约「quoted path（"…"，C 风格转义）→ 去引号并反转义」，但 unquoteC
的 switch 只处理 n/t/" /\\ 与 \ooo 八进制。git 的 quote_two 对控制字符还会产出
字母转义 \a(0x07) \b(0x08) \f(0x0C) \v(0x0B) \r(0x0D)——落进 default 分支被
原样保留成字面「反斜杠+字母」。
core.quotepath=true 下 git 输出 `+++ "b/bel\ax.go"` 时 DiffPath 返回
`bel\ax.go`（字面残渣）≠ 真实仓库路径 `bel\x07x.go` ⇒ 下游按路径查 map 静默
落空，整块 diff 丢失（与 #35 同一失败类，缺口是转义表缺项）。
## 修法
unquoteC 的 switch 补齐 git quote_two 字母转义全集：
- `a` → 0x07 BEL、`b` → 0x08 BS、`f` → 0x0C FF、`v` → 0x0B VT、`r` → 0x0D CR；
- 既有 n/t/\"/\\ 与 \ooo 八进制、未知转义原样保留（保守）不变；
- 同步更新 unquoteC godoc，钉住「git quote_two 字母转义全集」。
## 用例（diffx/unquote_c_test.go）
- TestUnquoteCGitLetterEscapes：\a/\b/\f/\v/\r 逐形态解析出真实控制字符；
  \n/\t/\"/\\ 既有行为不回退；未知转义原样保留；
- TestDiffPathGitLetterEscapesEndToEnd：`+++ "b/bel\ax.go"` 与八进制形态
  `+++ "b/bel\007x.go"` 同解为 `bel\x07x.go`，且 SplitUnifiedDiff 的 map 键
  就是真实路径（不再静默落空）；
- TestDiffPathMoreGitLetterEscapes：\b 形态（issue 探针对齐）+ 无字面反斜杠残留。
反向验证：把 unquoteC 退回旧 switch 后 3 组用例转红（\a/\b/\f/\v/\r 全部
保留字面反斜杠+字母），恢复后全绿。
## 门禁（本地实跑）
- GOWORK=off go build ./... ✅
- GOWORK=off go vet ./... ✅
- GOWORK=off go test -race -count=1 ./... ✅ 9 个包全绿
- GOWORK=off golangci-lint run ./... ✅ 0 issues
- gofmt -l . ✅ 空
Closes #154

### 修复(spill)：存档名字符集与提示定位符同集——Save/ValidateName 放行的名字经 TruncHint→ParseHint 往返无损（#153）

## 根因
写/读侧名字判据只走 pathx.IsSafeFileName（只拒分隔符/点段/盘符）——空格、CJK、
冒号、加号全放行；而提示定位符契约的字符集是 [A-Za-z0-9._-]+。同包内两份判据
脱节，Save/ValidateName 放行的名字经 TruncHint→ParseHint 后：
- 含空格/冒号等：定位符被静默截断成前缀（"archive.log 备份" → "archive.log"），
  同会话恰有同前缀旧存档时按结构化定位符取回读到的是**另一份存档**；
- 含 CJK：定位符整个丢失（("", true)），截断中段无从取回。
## 修法（收口到同集，issue 方案 a）
- 抽出 locatorNamePattern = `[A-Za-z0-9._-]+` 作为唯一字符集：hintLocatorRe 的
  捕获组与 locatorNameRe（锚定形态）共用，改善「判据同一份」声明覆盖字符集；
- sanitizeName 要求两条都过：locatorNameRe 字符集 + pathx.IsSafeFileName；
  ValidateName / Save / ReadPage 经同一入口，写侧与读侧同判据；
- 首尾空白**不再静默裁剪**、直接判非法（裁剪会让 ValidateName 放行一个 TruncHint
  原样渲染时带空白的名字，`spill: a.txt` 解析不到定位符，往返同样断裂）；fail-closed。
兼容性注记：Save/ValidateName/ReadPage 对 `[A-Za-z0-9._-]` 之外的名字（带空格 /
CJK / 冒号 / 加号 / 首尾空白）由放行收紧为 ErrBadName。此前经过提示往返本就
截断/丢失，属缺陷收口；仓内与 bianque 消费方（生成的存档名为纯 ASCII
`<unixnano>-spill.txt`）不受影响。
## 用例（spill/name_locator_charset_test.go）
- TestNameCharsetMatchesHintLocator：合法名逐个往返无损；字符集外名字
  （空格/CJK/冒号/加号/首尾空白/制表符/换行）在 ValidateName 与 Save 一律
  ErrBadName 且不落盘；
- TestSaveRejectsNameThatWouldTruncateLocator：issue 场景复现（"archive.log 备份"
  被拒、旧存档 "archive.log" 不受影响、清单仅一份）；
- TestLegalNameFullChainSaveHintParseRead：Save→TruncHint→ParseHint→ReadPage
  全链路取回同一份内容。
反向验证：把 sanitizeName 退回旧实现（pathx.IsSafeFileName + TrimSpace）后
前两组用例转红（ValidateName("archive.log 备份") 返回 nil），恢复后全绿。
## 门禁（本地实跑）
- GOWORK=off go build ./... ✅
- GOWORK=off go vet ./... ✅
- GOWORK=off go test -race -count=1 ./... ✅ 9 个包全绿
- GOWORK=off golangci-lint run ./... ✅ 0 issues
- gofmt -l . ✅ 空
Closes #153

### 修复(spill)：ParseHint 只在完整提示框内判截断与取定位符——正文不再能伪造旗标/劫持存档（#152）

## 根因
ParseHint 的判据是「全文 strings.Contains("输出超预算已截断") + 全文最左的
`spill:([A-Za-z0-9._-]+)` 匹配」，而提示在真实链路里插在输出中段
（budgetTool 拼 head + hint + tail）：
- 正文（模型/命令可控）里出现 `spill:xxx` 字样即抢占真实存档名，按结构化定位符
  取回会读到另一份存档（或错档）；
- 未截断的输出正文只要含「输出超预算已截断」字样即被误报 truncated=true。
## 修法
新增 hintBoxRe 钉住 TruncHint 三种形态的公共骨架（固定开头
「…【输出超预算已截断：省略中段 N 字节（全长 M）」+ 同一行固定结尾「】…」）：
- 截断旗标只认**完整提示框**（残缺片段/正文里的同名字样不触发）；
- 定位符只在提示框内取（正文头段/尾段里的 spill: 字样都不参与）；
- 多个完整提示框时取最后一个（嵌套截断/拼接输出，后出现的是外层提示）；
- TruncHint 的输出逐字节不变，前端契约不受影响。
## 用例（spill/hint_region_test.go）
- TestParseHintIgnoresBodyText：issue 探针三条（正文伪造定位符 / 指向同会话另一份
  真实存档 / 未截断输出含标记字样）+ 残缺提示框不判截断；
- TestParseHintHintInsertedMidOutput：真实布局 head + hint + tail，头尾同时带
  伪造定位符；
- TestParseHintThreeShapesRoundTrip：三种形态逐形态往返；
- TestParseHintMultipleBoxesTakesLast：多提示框取最后一个。
反向验证：把 ParseHint 退回旧实现后新用例 3 组转红（复现 loc=evil.locator /
older-archive.txt / truncated=true），恢复后全绿。
## 门禁（本地实跑）
- GOWORK=off go build ./... ✅
- GOWORK=off go vet ./... ✅
- GOWORK=off go test -race -count=1 ./... ✅ 9 个包全绿
- GOWORK=off golangci-lint run ./... ✅ 0 issues
- gofmt -l . ✅ 空
Closes #152

### 修复(textutil,compact,conversation)：ChunkLines 真实上界钉源、EstimateTokens 公式与截断上限对齐实现（#87 #88）

- #87：ChunkLines 声明侧修法（三处承诺对齐实现）——godoc/README 改述真实上界
  ≤ max(target, hard)（多行凑片 ≤target 且不跨行；单行含换行 ∈ (target,hard]
  整行成片到 hard，超 hard 硬切），补 target=hard=R 严格上界用法；新增夹具覆盖
  触发区（单行=target/target+1/300/400/401、短行夹长行、全短行收紧回 target），
  替换绕开触发区、不具把关能力的旧断言面
- #88 A：compact.EstimateTokens godoc 改述实际口径（RuneUnitsCJK 单位计量 +
  UnitsToTokensCJK 向上折算，30 汉字 20 token、纯 rune 公式给 10 差 2 倍），
  并明写与 textutil.EstTokens 是量纲差不可混用；测试钉公式与 textutil 同源
- #88 B：conversation 截断改按 n-1 截再补省略号，QuestionCap/AnswerCap 声明为
  「截断内容+省略号合计」——截断分支产出恒 ≤ cap（曾为 cap+1），恰好 cap 原文不动；
  测试钉 cap/Render 行级上限

### 修复(codeintel)：polyglot 补 shell 词法函数表与 .mjs/.cjs/.pyw 扩展名（#83）

- shellFuncRe 两形态：POSIX name() {（含 function name() { 混合）与
  function name {，口径与 argus internal/langcap 对齐；scanShell 名字+行号
  最小面，Line 计数三扫描器同口径（textx#71）
- polyExts/polyScanners 查找表替 switch：.pyw 归 py、.mjs/.cjs 归 js、
  .sh/.bash 归 shell
- 顺手现代化：sort.Strings/SliceStable/Slice → slices.Sort/SortStableFunc/
  SortFunc（go 1.21+，地板内合法）
close #83

### 修复(codeintel)：定义行去重键扩为 int64，根除 fid>4096 / line>2^20 碰撞漏报（#63）

References / GoCallers / PreciseCallers 三处共用的 (fid<<20)|line int32
键只给 fileID 留 12 位、行号 20 位：maxFiles>4096 时 fid 位溢出
（fid=4096 键恒等 fid=0）、单文件超 2^20 行时行号位环绕——两路都把真
引用误判为定义行剔除，静默漏报。改为 defLineKey: int64(fid)<<32 |
uint32(line)，对 int32 全域单射无碰撞面。

### 修复(compact)：countGroupsToCover 恰好覆盖完 gap 不再误判覆盖不完退半量（#62）

退化分支只在全组扫完仍未覆盖（循环自然耗尽）时触发；n=len-1 恰覆盖
返回 len-1、n=len 全组覆盖钳到 len-1。旧判据 n >= len-1 把恰覆盖也打进
退半量，SelectAfterOverflow 移组不足 → 摘要请求再溢出 → 白烧一轮
provider 重试。

### 修复(textutil)：SanitizeFileStem 消解纯路径点主干 "."/".."（textx#51）

纯点主干不含任何可映射字符、按字符映射原样穿透，而它们正是目录指代
token——doc 点名的目录穿越威胁的最简形态：filepath.Join(dir, "..")
解析到父目录（实测 ".." 主干把落点甩出 /var/records）。现在 "."/".."
精确匹配归一为 "-"（与其余被消毒字符同待遇）；内嵌点（"a..b"、"...")
非路径 token，行为不变。
测试：TestSanitizeFileStemDotTokens（契约表：纯点归一 + 内嵌点不动 +
既有映射约定）与 TestSanitizeFileStemNoTraversalJoin（Join 端到端落点
不逃出目标目录），先红后绿。

- 构建：依赖地板对齐——pkg → v0.61.4
- 构建：依赖地板对齐——pkg → v0.61.3
- 构建：依赖地板对齐——pkg → v0.61.2
- 构建：依赖地板对齐——pkg → v0.61.2
- 构建：依赖地板对齐——pkg v0.60.0 → v0.61.1

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.90.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.89.1` | `v0.90.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.89.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.89.0` | `v0.89.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.89.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.88.1` | `v0.89.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.88.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.87.0` | `v0.88.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.87.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.85.0` | `v0.87.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.85.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.84.0` | `v0.85.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：三方依赖全量升级到最新（2026-12-20）

- gotyped
由三方依赖升至最新兼容版 + go mod tidy 生成；本地 go build/vet/test 全绿。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.84.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.83.0` | `v0.84.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.83.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.79.0` | `v0.83.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.82.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.79.0` | `v0.82.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.79.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.76.0` | `v0.79.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(ci)：go-version 1.24 → 1.26——go.mod 指令随 pkg v0.48.0 顶高，CI 工具链同步（matrix-tools#210 同款，#214 未合前的手工补位）
- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.48.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.44.0` | `v0.48.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.46.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.45.0` | `v0.46.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.41.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.40.0` | `v0.41.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.40.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.39.0` | `v0.40.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.38.0

pkg v0.38.0（minor 新增，无 API 变更）落地，发版时刻地板时效门禁要求追平。
兼容性实测：go build / go vet / go test -race -count=1 ./... 全绿，go mod tidy -diff 无漂移。

- 杂务(deps)：依赖地板追到最新——pkg v0.37.6 / concurrency v0.29.0 / logx v0.8.11（按本仓依赖取齐）

发版时刻地板时效门禁要求追平。concurrency v0.29.0 为纯新增（四原语 feat），无 API 变更。
兼容性实测：go build / go vet / go test -race -count=1 ./... 全绿，go mod tidy -diff 无漂移。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.37.4

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.37.3` | `v0.37.4` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(build)：补统一 Makefile——本地 ci 门禁与共享 CI 同口径（agentkit#138）
- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.37.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.34.1` | `v0.37.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


- 测试(codeintel)：去掉 defLineKey 恒等断言（staticcheck SA4000）

## [v0.16.0] — 2026-12-12

### 新增(codeintel)：语言×能力矩阵收录 Vue SFC 与 YAML/Helm 图层（#134）

langcap 是「哪个能力覆盖哪些语言」的**声明面**（解析器留在消费方）。本 PR 把
issue 诉求的三个扩展名收录进词法扫描面，口径回归单源。
## 改动
- codeintel/langcap.go：
  - 新增三个语言族：VueExts{.vue} / YAMLExts{.yaml,.yml} / HelmExts{.tpl}；
  - ScanExts 并入这三个族（词法图层扫描参与面）；
  - extLang 登记 ".tpl" → "Helm"（否则工具描述口径会静默透出扩展名本身）。
- codeintel/langcap_test.go：
  - wantScan 随族并集更新（真单源：改族即改面）；
  - 新增 TestLangcapVueYamlHelmFaces——钉住**面之间的差异**（见下）。
## 为什么 .tpl 只进扫描面、不进分块面
Helm 命名模板语义与 YAML 不同（模板插值 + define/include 名字空间）⇒ 进语义
分块面会把「名字引用」当「结构引用」切块。issue 明确建议只进扫描面。
## 为什么 .vue / .yaml / .yml 不进函数级 diff 面
SFC 单文件多个脚本块、YAML/Helm 无函数体 ⇒ 强行进 FuncDiffExts 会让函数级
diff 的解析器去解一个不存在的结构。
## 判据（用例 + 变异自证）
新增用例 TestLangcapVueYamlHelmFaces 钉住四条：三个新扩展名在 ScanExts 内；
都不在 FuncDiffExts 内；.tpl 不在 ChunkExts 内而 .vue/.yaml/.yml 仍在（既有
分块面不被本次改动动过）；.tpl 展示名为 "Helm"。
变异自证（两次都按预期转红）：
- 从 ScanExts 摘掉新族 ⇒ 「ScanExts 应含 ".vue"」红；
- 把 .tpl 泄进 ChunkExts ⇒ 「ChunkExts 不应含 .tpl」红。
## 门禁（本地实跑）
GOWORK=off go build ./... ✅
GOWORK=off go vet ./... ✅
GOWORK=off go test -race -count=1 ./... ✅ 9 个包全绿
嵌套模块 gotyped：go test ./... ✅
gofmt -l . ✅ 空
Refs oagentkit/textx#134

## [v0.15.0] — 2026-12-11

### 新增(offload)：占位文本产出点补写入侧自检 + RenderValid 双出口

## 为什么
占位文本契约自述「path 由写入侧 StorePath 与解析面共用的 validRelPath 双向净化
（写入侧产出后自检、解析面收下前校验）」——但**自检只落在 StorePath 与 Parse
两处，Render 这一处没有**：Render 是手工组装 Ref 时的产出点（宿主复用已落盘
对象重建占位），不经 StorePath，于是 r.Path 原样写进字段区：
- 含空格的 Path 直接破坏字段分词（"blobs/a b/x.png" → 字段区多出一个裸词），
  产出的占位文本 Parse 恒 false；
- 「这条历史上外置过什么」的对账/审计静默漏条目；
- 占位文本是跨轮复用的串，坏文本会逐轮存续。
## 改了什么
- Render 的实现抽出共享的 renderChecked：渲染与写入侧自检同一份实现，两条出口
  的文本必逐字节相同，自检判据也只此一份；
- 新增 RenderValid(r Ref, hint string) (string, bool) 双出口：r.Path 过既有
  validRelPath（path.go 里那份，与解析面共用，**不复制**）且 kind/id 非空
  （Parse 的字段齐全要求）时返回 (文本, true)；否则返回 ("", false)——fail-closed，
  不产出任何文本（宁可不出，也不产出解析面必拒的坏串）；
- Render 的签名与**输出逐字节不变**（既有消费方零影响），godoc 钉死前置条件并
  指向 RenderValid；包注释补上「写入侧自检在产出点」这一节；
- 补用例：Render 输出逐字节不变的钉用例、**往返性质测试**（合法输入域内 Render
  产物必须 Parse 成功且字段逐字相符）、非法 Path 判红表（含空格/路径穿越/绝对
  路径/点段/非法字符集/空路径）、空 kind/id 判红、判红时 Render 仍保持既有语义。
## 兼容性实测
go build ./... / go test -race ./... 全绿，golangci-lint 0 issue，gofmt 干净。
导出面只增不改（新增 RenderValid 一个函数），Render 的签名与语义未变
⇒ apidiff 无 BREAKING。

### 新增(spill)：补写侧原语 Save + 会话目录/文件名判据器

## 为什么
spill 的包注释自述「写侧清理共用同一套文件名净化、会话隔离……各写一份必漂移」
——但这句单源声明此前只覆盖了**读侧与清理侧**：写侧建文件完全不在单源内。
全包导出面（TruncNote/TruncHint/ParseHint/List/ReadPage/Prune/Page/Item…）
没有任何 Write/Save，宿主要产出 <root>/<sessionID>/<name> 合规存档文件，只能在
本包外重写目录拼装与文件名净化——恰恰是包注释警告会漂移的那份判据。
## 改了什么
两档都做（issue 给的是「或」，此处按判据面缺口一次补齐）：
- 新增 Save(root, sessionID, name string, r io.Reader) (int64, error)：
  写侧落盘。落点与读侧（List/ReadPage）**同一份判据**——会话目录由 SessionDir
  拼装、文件名由 sanitizeName 校验；目录不存在自动创建（MkdirAll），同名覆盖写
  （O_TRUNC）；错误上下文带落盘路径（path=...），宿主可直接定位到出问题的文件；
- 私有 sessionDir 导出为 SessionDir(root, sessionID) (string, error)：
  **沿用包内既有形态**（私有判据本就返回 error——root 未装配 / 会话标识非法两种
  拒绝态不能丢，故不按 issue 原文的 string 单返回值导出）；
- 新增 ValidateName(name string) error：文件名判据器，与 sanitizeName 同一份
  判据（pathx.IsSafeFileName），不合规则返回 ErrBadName；
- 包注释补上「写侧落盘与清理共用同一套」的覆盖面。
## 兼容性实测
go build ./... / go test -race ./... 全绿，golangci-lint 0 issue，gofmt 干净。
本包定级 Stable，只允许 additive 变更：本次**只有新增导出符号**（Save /
SessionDir / ValidateName），既有导出符号的签名、语义、默认值一律未动
（私有 sessionDir 更名为导出 SessionDir 是私有面变化，不影响既有导出面）
⇒ apidiff 无 BREAKING。
补用例：落盘后读侧可取回（List/ReadPage 往返）、覆盖写、非法名拒收（判 ErrBadName
且不留文件）、非法会话标识/空根目录/空读入器拒收、落盘失败时错误上下文含路径、
ValidateName 与 SessionDir 的判据表。

### 新增(textutil)：补 ClampRuneBoundary 的前向对偶原语 + spill 改调单源

## 为什么
textutil 只导出回退向的切点钳制（ClampRuneBoundary），前向扫描在家族内散落
三仓各写一份（oekit/pkg/stringx、runtime/pacer、本仓 spill）——改判定（如换行
序列、坏 UTF-8 容忍度）时四处漂移，没有单源面可依。
本仓内还有一处同仓跨包重复：spill.ReadPage 的回退扫描与 ClampRuneBoundary
同判据却各写一份。
## 改了什么
- textutil 新增 ClampRuneBoundaryForward(s, n)：把字节下标**前进**到所在 UTF-8
  字符的起始边界，是 ClampRuneBoundary 的前向对偶（回退向把切点拉到上一个字符
  起点，前向向推到下一个——差别只在「被跨过的字符归谁」，判据同源）；
- spill.ReadPage 的两处内联扫描改调 textutil 原语：回退处用 ClampRuneBoundary，
  进度保底处用 ClampRuneBoundaryForward；
- 补用例：前向原语的边界用例表（起点/续字节中间/末尾/超界/负数/空串/尾部坏
  UTF-8）、两向对偶性质用例、spill 侧分页边界黄金值用例（逐页 offset/bytes/
  content/NextOffset 钉死）。
## 兼容性实测
- 行为等价性用差分实测自证：把改前内联扫描与改后原语调用在 38 万余条随机输入
  （含坏 UTF-8、随机字节、多字节为主）上逐例比对，cut 值零差异；
- go build ./... 与 go test -race ./textutil/ ./spill/ 全绿；
- 导出面只增不改（新增一个函数），既有签名与行为逐字不变 ⇒ apidiff 无 BREAKING。
跨仓三处（oekit/pkg/stringx、runtime/pacer 等）不在本仓范围，未改。

### 修复(textutil)：ChunkLines 缺省参数导出成常量 + 空白文本契约写进 godoc

## 为什么
ChunkLines 的缺省 target/hard 硬编码 160/400，调用方与测试只能抄字面量——
无法引用「与缺省一致」的语义（家族自要求「三处声明同源」不齐）。
godoc 承诺 join(所有片) 严格等于原文，但空白文本（TrimSpace 后为空）返回 nil
时片集合为空 ⇒ join(片)==""≠原文，契约在边界输入下断裂且文档未限定：
按序归并的消费方遇空白输入会静默拿到空串。
## 改了什么
- 导出 DefaultChunkTarget=160 / DefaultChunkHard=400，缺省分支改为引用它们；
- godoc 补限定：TrimSpace 后为空的输入返回 nil，此时往返契约不适用；
- 裁决：**改文档不改行为**。既有测试已钉死「空白返回 nil」，改成返回原文单片
  会改变既有消费方看到的片集合（空白输入从「无片」变成「一片」），属于语义变更。
  空白文本本就无可分行的内容，返回 nil 是「无内容可切」的显式表达，不是丢内容；
- 补用例：缺省常量值钉死 + 缺省分支与显式传常量逐片等价 + 空白输入契约
  （空白 → nil 且归并为空串；含首尾空白的非空白输入往返仍成立）。
## 兼容性实测
go build ./... 与 go test -race ./textutil/ 全绿；导出面只增不改（新增两个常量），
既有函数签名与行为逐字不变 ⇒ apidiff 无 BREAKING。

### 重构(textutil)：TruncNote 更名 TruncWithNote + 旧名保留 Deprecated 别名一个 minor

## 为什么
textutil.TruncNote（截断并加注记的原语）与 spill.TruncNote（溢出留痕的参数
结构体）同名异义——同一模块两个导出标识符语义完全无关：
- engine 类消费方（截断 + 落盘提示大概率同用）双 import 时必有一方要 alias；
- 全局 grep「TruncNote」双向混淆，定位不到到底说的是哪一个。
## 改了什么
- textutil 侧截断原语更名 TruncWithNote（语义未变，逐字同实现）；
- 旧名 TruncNote 保留为 Deprecated 别名**一个 minor 周期**，godoc 带
  「Deprecated:」标准标注 → 别名期内外部调用点无需改代码即可继续编译与运行；
- spill 侧结构体 TruncNote **不改名**（改名的是 textutil 侧——它是函数，撞名时
  函数改名不破坏结构体的字段字面量用法）；
- 仓内消费点核查：textx 仓内除定义外无 textutil.TruncNote 调用点，无需迁移；
- 补用例：新名行为用例 + Deprecated 别名与新名逐字同效用例（别名期满移除前，
  这条用例即失效信号）。
## 兼容性实测
go build ./... 与 go test -race ./textutil/ 全绿，golangci-lint 0 issue。
导出面：TruncNote 保留（Deprecated）+ 新增 TruncWithNote ⇒ 无符号删除、
无签名变更 ⇒ apidiff 无 BREAKING；发版时 CHANGELOG 需按「更名 + 别名期」
口径标注（措辞由发版侧写）。
跨仓调用点（oagentkit/llm、oagentkit/rag、yi-nology/argus-service 共 11 处）
不在本仓范围，未改——别名期内它们仍可编译运行，可各自在窗口期内迁移。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.78.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.76.0` | `v0.78.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.76.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.73.0` | `v0.76.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.75.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.73.0` | `v0.75.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.73.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.71.0` | `v0.73.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.71.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.70.1` | `v0.71.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.70.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.70.0` | `v0.70.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.70.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.69.0` | `v0.70.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


- 文档(readme)：同步 textutil/spill/offload 的导出面变化 (#129 #130 #131 #132 #133)

## 为什么
本轮五条 issue 改了三个包的导出面（新增常量与原语、更名 + 别名、新增写侧
原语与双出口）——README 的包职责表是「人看的真相」，不改就与 godoc 漂移。
## 改了什么
- textutil：补缺省常量 `DefaultChunkTarget`/`DefaultChunkHard`、切点 rune
  边界钳制两向（回退 `ClampRuneBoundary` / 前向 `ClampRuneBoundaryForward`）、
  截断注记原语更名 `TruncWithNote`（旧名别名期内保留）；
- spill：补写侧落盘（`Save` + `SessionDir`/`ValidateName` 判据单源）；
- offload：补占位文本产出点的写入侧自检（`RenderValid` 双出口）。
## 兼容性实测
纯文档改动（README.md），不改任何代码路径 ⇒ 无行为差异，无需额外验收。


## [v0.14.1] — 2026-12-05

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.69.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.68.2` | `v0.69.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.68.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.61.4` | `v0.68.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.65.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.61.5` | `v0.65.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.61.5

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.61.4` | `v0.61.5` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.14.0] — 2026-11-26

### 新增：承接 goagent-kernel 对话域上下文工程三包——budget/spill/offload

自 goagent-kernel 平移（归属评测 2026-11-26，kernel#504 同 wave）：三包判据
主语是会话上下文（输入分段计量/输出溢出存档/大对象外置），不是多智能体编排，
按概念域分派归 textx（与 compact/conversation 同层姊妹包）。
- 导出面与判据逐字未变（零 kernel 内部依赖，仅 oekit/pkg）；
- budget.go 生命周期注释改为 org 通行约定（api-lifecycle 门禁不随迁）；
- compact.go 注释去掉 contract/checkpoint 死引用（kernel 内部件不在此仓）；
- AGENTS.md/README 包清单 6→9、依赖面补 pathx、边界表新增编排判据/roundguard 指向。

- 构建：依赖地板对齐——pkg → v0.61.4
- 构建：依赖地板对齐——pkg → v0.61.3
- 构建：依赖地板对齐——pkg → v0.61.2
- 构建：依赖地板对齐——pkg → v0.61.2

* build: 解决 go.mod 地板冲突（rebase 时同 module 两行版本取高者）
* build: 解决 go.sum 冲突（rebase 时同 module 两版本取高者）

- 构建：依赖地板对齐——pkg v0.60.0 → v0.61.1

## [v0.13.0] — 2026-11-23

### 新增(gotyped)：go/types 精确调用边抽取——嵌套模块隔离重依赖（#106）

codeintel 词法面（go/ast 文本定性）对同名函数/跨包调用判不准（同名假边）；
本嵌套模块经 go/packages 全量类型解析 + typeutil.Callee types 级定位，
产出精确 caller→callee 边（结构化 Symbol 端点：Dir/Recv/Name，键格式化
留给消费方）。提出方 argus v5.10.0 生产实证（oagentkit/textx#106）。
嵌模块理由：go/packages 重依赖抬 tier 0 根模块地板（AGENTS 铁规：本仓只
依赖 oekit/pkg）——registry/nacosimpl 同款纪律，消费方按需引入，零 cgo。
边界如实声明：接口分派不建实现间边（宁缺勿假）、包级函数字面量不产边、
_test.go 不在装载面、stdlib/外部剪掉。失败语义：无 go.mod/Load 失败/任一
仓内包带 Errors（半成品宁可不交）/文件超 MaxFiles（DefaultMaxFiles=3000，
宁降级不可失控），一律 error 由调用方降级词法面。
测试：testdata/probe 已知拓扑全量断言（lib.Helper vs util.Helper 同名
跨包精确分边——词法面经典假边源；方法 Recv 端点；根包空 Dir）+无 go.mod/
文件上限/键形态。根模块零改动（go.work 未建，CI 按需扩）。

### 新增(codeintel)：语言×能力矩阵单一事实源 langcap（#107）

「哪个能力覆盖哪些语言（哪些扩展名、什么精度档）」的程序面唯一出处。
提出方 argus v6.6.0 生产实证：能力矩阵在 langcap/graph/funcdiff/文档四处
手抄，漏载点三处、口径漂移多处（oagentkit/textx#107）。
- 语言族扩展名最小声明单元 + 能力面派生（ScanExts/FuncDiffExts 由族并集
  派生保持真单源；ChunkExts 语义分块面刻意独立不并集——同一语言不同能力
  参与面不同，收敛的是声明处不是覆盖面）
- PolySymbolExts 声明面与本包 polyglot 执行面（polyExts 键）等值，测试钉死
- PreciseEdgeLangs typed 调用边覆盖语言（Go 走 go/types 唯一路径）
- 描述口径派生：LangsOf 去重保序（未知扩展名原样透出）/ JoinLangs / HasExt
测试六组：派生面=族并集等值/ChunkExts 独立性（有意并族须改测试写明理由）/
声明面↔执行面等值防漂移/描述口径/成员判定/typed 边声明。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.60.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.59.0` | `v0.60.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.59.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.58.2` | `v0.59.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.58.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.58.0` | `v0.58.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.58.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.57.1` | `v0.58.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.57.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.56.0` | `v0.57.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.56.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.55.1` | `v0.56.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.55.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.55.0` | `v0.55.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.55.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.52.0` | `v0.55.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.52.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.51.0` | `v0.52.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.51.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.50.0` | `v0.51.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.50.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.48.0` | `v0.50.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


- CI：tag push 也触发门禁（与 oekit 侧同口径）

各仓 CI 薄调用层此前只监听 main push / PR / manual ⇒ 打 tag 不触发 CI：
tag 那一刻没有独立证据（tag 受保护、不可重打，而「tag 后才暴露的错」一个都跑不到）。
本 PR 只加一行：on.push 下加 tags: ['v*']，让 tag 推送也跑共享 workflow
（Lint / Test / CHANGELOG coverage / Receipts / 矩阵登记检查），
与 oekit 侧的薄调用层同口径。
关联：oagentkit/.github 的 tag 面接线。

- CI：收敛到共享 reusable workflow oagentkit/.github/go-ci

规则统一在 oagentkit/.github 维护；本仓只保留按仓参数（go 1.26）。嵌套模块交由 test-nested 自动测试。


- 文档(AGENTS)：错误协议宣告对齐实际（stdlib 同型 sentinel；BizError 限 HTTP 宿主，本 org 库层不用）

- 回滚：回退误直推的薄调用层整文件重写

上一条 4d0d5a7 是我本地跑 .github/scripts/sync-callers.sh 探针时**误用脚本默认模式
（直推 main）**推上去的，两个问题：
1. 它按模板**整文件重写**了 ci.yml ⇒ 删掉了 concurrency 块（并发取消失效）
   与薄调用层的说明注释 —— 同步器的模板早已与 14 个真实调用层漂移，
   而脚本**静默**按模板重写，不报差异。
2. 提交说明写的是「收敛到共享 reusable workflow」，而本仓**早已是**薄调用层
   ⇒ 说明与实际改动不符（实际只该加一行 tag 触发）。
本条把文件还原；正式改动（tag push 触发）改走 PR，且只加一行，
不顺手套用那个会删内容的同步器。
同步器的模板漂移与默认模式（默认直推 main）另在 oagentkit/.github 修。


- 测试：修 SA4010——execKeys 冗余变量删除（追加结果从未读）

## [v0.12.0] — 2026-11-14

### 新增(textutil)：下沉 增量 UTF-8 解码器

新增 textutil.Decoder：字节流按任意切块喂入即产出安全文本，三条契约
（不完整尾字节留存、非法字节消费 1 字节吐 U+FFFD 防死循环、Flush 逐字节
清账）与宿主参考实现 bianque internal/terminal/utf8stream.go 语义等价。
API 面：New() *Decoder / Decode([]byte) string / Flush() string。
测试：全切点还原、逐字节喂入、截断残留 Flush、七类非法字节向量、
跨块交错死循环回归、空块、状态隔离、stdlib ToValidUTF8 交叉对账。

### 修复(textutil,compact,conversation)：ChunkLines 真实上界钉源、EstimateTokens 公式与截断上限对齐实现（#87 #88）

- #87：ChunkLines 声明侧修法——godoc/README 改述真实上界 ≤ max(target, hard)（多行凑片 ≤target 不跨行；单行含换行 ∈ (target,hard] 整行成片到 hard、超 hard 硬切），补 target=hard=R 严格上界用法；测试夹具补触发区（单行=target/target+1/300/400/401、短行夹长行、全短行收紧回 target）
- #88：A 面 compact.EstimateTokens godoc 改述实际口径（RuneUnitsCJK 单位计量 + UnitsToTokensCJK 折算，30 汉字 20 token、过期纯 rune 公式给 10 差 2 倍）并钉与 textutil 同源；B 面 conversation 截断改按 n-1 截再补省略号，QuestionCap/AnswerCap 声明为「截断内容+省略号合计」——截断分支产出恒 ≤ cap（曾为 cap+1）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.47.0

* chore(deps): 依赖地板追到最新——github.com/oekit/pkg v0.48.0
| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.44.0` | `v0.48.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
* chore(ci): go-version 1.24 → 1.26——go.mod 指令随 pkg v0.48.0 顶高，CI 工具链同步（matrix-tools#210 同款，#214 未合前的手工补位）
---------
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


- 格式(textutil)：gofmt decoder_test.go（CI Lint 门禁）

## [v0.11.0] — 2026-11-12

### 修复(codeintel)：polyglot 补 shell 词法函数表与 .mjs/.cjs/.pyw 扩展名（#83）

- shellFuncRe 两形态：POSIX name() {（含 function name() { 混合）与
  function name {，口径与 argus internal/langcap 对齐；scanShell 名字+行号
  最小面，Line 计数三扫描器同口径（textx#71）
- polyExts/polyScanners 查找表替 switch：.pyw 归 py、.mjs/.cjs 归 js、
  .sh/.bash 归 shell
- 顺手现代化：sort.Strings/SliceStable/Slice → slices.Sort/SortStableFunc/
  SortFunc（go 1.21+，地板内合法）
close #83

## [v0.10.9] — 2026-11-11

### 修复(conversation)：truncateLine 压平 U+0085/U+2028/U+2029 Unicode 行终止符（#75）

Render 的消费方是模型不是 CommonMark 渲染器——三个 Unicode 行终止符在模型
侧同样形成换行观感，Question/Answer 里塞 \u2028 即可伪造「用户:/助手:」
轮次行（与第九轮 \r 同理由的同清单残口）。压平为空格后 1 轮恒 2 行，新起
行的结构性注入面消除。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.44.0

Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


## [v0.10.8] — 2026-11-11

### 修复(codeintel)：polyglot 符号行号从名字捕获组起计（#71）

pyFuncRe/jsFuncRe 的 ^(\s*) 跨行吃掉 def/const 前的空行串（Go regexp 的 \s
含 \n，最左匹配在空行串起点落锚），Line 从匹配起点 m[0] 计数时偏小量 = 前置
空行数——get_definitions 指向定义上方，与 Go 侧正确行号跨语言不对称。scanPy
改从名字捕获组 m[4]、scanJS 改从已算好的名字组起点 s 计数（名字组不吃前置
空白，起点即定义行）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.43.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.42.0` | `v0.43.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.42.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.41.1` | `v0.42.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


## [v0.10.7] — 2026-11-10

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.41.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.40.0` | `v0.41.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.10.6] — 2026-11-09

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.40.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.39.0` | `v0.40.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


## [v0.10.5] — 2026-11-09

### 修复：textx 第三轮 issue 清零（#62 #63）

* fix(compact): countGroupsToCover 恰好覆盖完 gap 不再误判覆盖不完退半量（#62）
退化分支只在全组扫完仍未覆盖（循环自然耗尽）时触发；n=len-1 恰覆盖
返回 len-1、n=len 全组覆盖钳到 len-1。旧判据 n >= len-1 把恰覆盖也打进
退半量，SelectAfterOverflow 移组不足 → 摘要请求再溢出 → 白烧一轮
provider 重试。
* fix(codeintel): 定义行去重键扩为 int64，根除 fid>4096 / line>2^20 碰撞漏报（#63）
References / GoCallers / PreciseCallers 三处共用的 (fid<<20)|line int32
键只给 fileID 留 12 位、行号 20 位：maxFiles>4096 时 fid 位溢出
（fid=4096 键恒等 fid=0）、单文件超 2^20 行时行号位环绕——两路都把真
引用误判为定义行剔除，静默漏报。改为 defLineKey: int64(fid)<<32 |
uint32(line)，对 int32 全域单射无碰撞面。
* test(codeintel): 去掉 defLineKey 恒等断言（staticcheck SA4000）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.39.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.38.0` | `v0.39.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


## [v0.10.4] — 2026-11-08

- 与 v0.10.3 相比无代码差异（版本号/打包变更）

## [v0.10.3] — 2026-11-08

### 修复(textutil)：SanitizeFileStem 消解纯路径点主干 "."/".."（textx#51）

Merge branch 'main' into fix/issue-51-dotdot

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.38.0

pkg v0.38.0（minor 新增，无 API 变更）落地，发版时刻地板时效门禁要求追平。
兼容性实测：go build / go vet / go test -race -count=1 ./... 全绿，go mod tidy -diff 无漂移。

- 杂务(deps)：依赖地板追到最新——pkg v0.37.6 / concurrency v0.29.0 / logx v0.8.11（按本仓依赖取齐）

发版时刻地板时效门禁要求追平。concurrency v0.29.0 为纯新增（四原语 feat），无 API 变更。
兼容性实测：go build / go vet / go test -race -count=1 ./... 全绿，go mod tidy -diff 无漂移。


## [v0.10.2] — 2026-11-08

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.37.4

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.37.3` | `v0.37.4` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追平 oekit BOM v0.2.9——pkg v0.37.4 / logx v0.8.10 / concurrency v0.28.4

## [v0.10.1] — 2026-11-08

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.37.3

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.37.1` | `v0.37.3` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(build)：补统一 Makefile——本地 ci 门禁与共享 CI 同口径（agentkit#138）

Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.37.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.34.1` | `v0.37.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


## [v0.10.0] — 2026-11-07

### 修复(compact)：microcompact 的节省量折算到 provider 口径——三个 token 数不再跨口径相减（#33）

## 根因
`maybeMicrocompact` 里 `before` 可能是 **provider 真实用量**（`usageTokens > 0`），
而 `saved` 来自 `applyClears`，是**本地估算**的增量。于是
`TokensAfter = before - saved` 是两种口径相减的杂交量。两个可判定的后果：
1. **三个数自相矛盾**：provider 说 5000、本地估出的节省 40 ⇒ 报「剩余 4960」，
   而真实剩余约 1000。`before - saved == after` 这个「自洽」是假的；
2. **门槛判错方向**（更坏）：`saved < MinTokenSavings` 用的也是本地口径。本地
   估算对中文系统性低估约 2 倍，真实能省几千 token 的清理在本地口径下只算几十，
   撞上 `DefaultMinTokenSavings(256)` 判 `below_savings` 不执行——**真 token 已
   超窗，轻量先手却在等一个永远不会到来的「够省」**。
附带项：`below_savings` 路径已填 `ClearedIDs` 却原样返回 `Messages`——报「清了
这些」而转写里找不到占位符。
## 修法
- `localBefore := EstimateTokens(msgs)` 始终留一份本地估算量做折算基准；
- 取到 provider 用量时，`saved = scaleToUsage(saved, localBefore, usageTokens)`
  ——按「本地节省 × provider 用量 / 本地总量」折算成同一口径，**先折算再比门槛、
  再相减**，三个数回到同一个量纲；
- 折算比的前提（被清条目与整段转写同 token 密度）写进 `scaleToUsage` 文档；
  取整向上（不得因取整把「省了一堆」折成 0）；`int64` 中间量防 32 位溢出；
- `ClearedIDs` 只在真正应用时填。
为什么不能反向折算：provider 只给了一个**整段**用量，没有「被清掉那几条各是多少」，
所以只能从本地增量往真实口径放大，不能反过来。
## 反向验证（两条，均实测红）
| 注入 | 报错 |
|---|---|
| 去掉 `saved = scaleToUsage(...)`（退回杂交口径） | `provider 口径下节省应按比例放大到门槛之上，实得 below_min_savings` |
| `below_savings` 路径仍填 `ClearedIDs` | `below_savings 不得报 ClearedIDs（转写原样返回却报「清了这些」）: [a]` |
## 用例（`compact/microcompact_oracle_test.go`）
- `TestMicrocompactUsageScalesSavingsIntoProviderOracle`：**成对**断言——同一份
  转写在本地口径下判 `below_savings`、在 provider 口径（×100）下必须
  `applied`，且 `saved` 恰为「本地节省 × 折算比」、`before - saved == after`。
  只断言有 usage 那条，一个把 saved 硬编码成大数的实现也能过；
- `TestMicrocompactNoUsageKeepsLocalOracle`：无 usage 时三个数全走本地口径且
  `saved == 转写前后估值差`（折算不得污染原有路径）。

### 修复(reportutil)：通道关联簇列表——共享签名但 eq 不同的等价项不再被拆成两簇各 1（#34）

* fix(diffx): `---` 头行也重置文件归属——截断块的 hunk 不再误归属给上一个文件（#31）
## 根因
包注释明确声明：
> `+++` / `---` / `diff --git` 行在任意位置都重置文件归属
实现只处理 `diff --git`（重置）与 `+++`（设归属），**从不看 `---`**。
于是截断/拼接形态（注释自称的兼容面）下，若某文件块只剩 `--- a/other.go`
头（`+++` 被截掉），其后的 hunk 会归属到**上一个文件**。消费方按行区间做
注入/定位就打错文件——而且是静默的：区间看起来完全合法，只是属于别的文件。
## 修法
头区状态机补 `--- ` 分支：命中即 `curFile = ""`。与声明对齐——hunk 归属
只认 `+++`，`---` 只负责把归属清空。`/dev/null` 侧不用特判（清空本来就是
它的效果）。
## 用例
新增 `diffx/hunk_minus_header_test.go`：
1. **`TestHunkLinesMinusHeaderResetsOwner`**——`a.go` 正常一块 + 只剩 `---`
   头的截断块 + hunk：断言 `a.go` 只有原始那一个区间、`other.go` 不入表、
   表里只有一项。
2. **`TestHunkLinesMinusHeaderNormalForms`**（成对对照）——完整块（`---` 清空
   → `+++` 设归属）、新增文件（`--- /dev/null`）、删除文件（`+++ /dev/null`
   不设归属）三种形态都不受新分支影响。
## 反向验证
去掉 `---` 分支：
```
--- FAIL: TestHunkLinesMinusHeaderResetsOwner
    hunk_minus_header_test.go:17: a.go 只该有原始那一个区间，
        实得 [[1 1] [10 11]]——截断块的 hunk 被误归属过来了
```
`[10 11]` 正是 `other.go` 那块的区间。
## 验证
`go test ./...` 全绿。
关联 oagentkit/textx#31
* fix(reportutil): 通道关联簇列表——共享签名但 eq 不同的等价项不再被拆成两簇各 1（#34）
## 根因
`Aggregate` 的 `byChannel` 是 `map[string]*Group[T]`——**每个通道只记首见簇**。
于是这个形态必然拆散：
- A、B、C 共享签名通道 `x`
- `eq(A,B)=false`、`eq(B,C)=true`
B 建了新簇，但它拿不到通道注册（`if _, seen := byChannel[ch]; !seen` 明确写着
「首见者占位，后到者不抢通道」）；C 走通道 `x` 撞上的是 A，`eq` 不过就自成
第三簇。结果 B/C 明明相互等价，却永远分居两簇，`Count` 各为 1。
聚簇的用途正是「多份采样相互复现 ⇒ Count≥2 升级权重」。这个形态下复现信号
被**静默拆散**：三份采样看起来像三个各出现一次的问题，前面反复出现的同一个
缺陷被降权。
## 修法
`byChannel` 改为 `map[string][]*Group[T]`——通道关联**簇列表**：
- 匹配轮：通道命中后，按注册顺序对该通道下的**每个**簇试 `eq`，命中即并入；
- 建簇轮：每个新簇都在自己的所有通道下登记（不再只让首见者占位）；
- 签名里重复出现的通道只登记一次（否则同一簇在同一通道下有多份，匹配轮白跑）。
文档同步：`eq` 的表述从「与首见者等价才并入」改成「与**某个**既有簇的代表
等价才并入，不做链式传递」——原句在修好之后已不成立，留着就是错的。
## 用例
新增 `reportutil/aggregate_channel_test.go`：
1. **`TestAggregateSharesChannelAcrossGroups`**（判别式）——`alpha`/`beta`/`beta`
   共享通道 `x`：断言 2 簇且 beta 的 `Count==2`。
2. **`TestAggregateStillJoinsFirstMatch`**（成对对照）——与首见簇等价时仍并入
   首见簇，「继续试其余簇」不得把明确等价的项推去另建新簇。
3. **`TestAggregateMultiChannelLookup`**——一个簇在 x/y 两个通道下都登记，
   后到者走任一路径都能找到它。
4. **`TestAggregateDuplicateChannelInSignature`**——签名里故意重复同一通道，
   结果不受影响（登记去重生效）。
## 反向验证
退回「每个通道只记首见簇」，复现的正是 issue 描述的三簇形态：
```
--- FAIL: TestAggregateSharesChannelAcrossGroups
    应为 2 簇（alpha 一通、beta 两通），实得 3 簇:
    [{...text:alpha... Count:1} {...text:beta... Count:1} {...text:beta... Count:1}]
```
两个 beta 各 `Count:1`。
## 验证
`go test ./...` 全绿。
关联 oagentkit/textx#34

### 修复(diffx)：`---` 头行也重置文件归属——截断块的 hunk 不再误归属给上一个文件（#31）

## 根因
包注释明确声明：
> `+++` / `---` / `diff --git` 行在任意位置都重置文件归属
实现只处理 `diff --git`（重置）与 `+++`（设归属），**从不看 `---`**。
于是截断/拼接形态（注释自称的兼容面）下，若某文件块只剩 `--- a/other.go`
头（`+++` 被截掉），其后的 hunk 会归属到**上一个文件**。消费方按行区间做
注入/定位就打错文件——而且是静默的：区间看起来完全合法，只是属于别的文件。
## 修法
头区状态机补 `--- ` 分支：命中即 `curFile = ""`。与声明对齐——hunk 归属
只认 `+++`，`---` 只负责把归属清空。`/dev/null` 侧不用特判（清空本来就是
它的效果）。
## 用例
新增 `diffx/hunk_minus_header_test.go`：
1. **`TestHunkLinesMinusHeaderResetsOwner`**——`a.go` 正常一块 + 只剩 `---`
   头的截断块 + hunk：断言 `a.go` 只有原始那一个区间、`other.go` 不入表、
   表里只有一项。
2. **`TestHunkLinesMinusHeaderNormalForms`**（成对对照）——完整块（`---` 清空
   → `+++` 设归属）、新增文件（`--- /dev/null`）、删除文件（`+++ /dev/null`
   不设归属）三种形态都不受新分支影响。
## 反向验证
去掉 `---` 分支：
```
--- FAIL: TestHunkLinesMinusHeaderResetsOwner
    hunk_minus_header_test.go:17: a.go 只该有原始那一个区间，
        实得 [[1 1] [10 11]]——截断块的 hunk 被误归属过来了
```
`[10 11]` 正是 `other.go` 那块的区间。
## 验证
`go test ./...` 全绿。
关联 oagentkit/textx#31

### 修复(diffx)：hunk 行数/起始行越界整块跳过——不再因整数下溢产出 end < start 的负区间（#32）

## 根因
`diffx.go` 的 hunk 解析把行数的解析错误丢掉了：
```go
cnt, _ = strconv.Atoi(m[2])
```
而 `hunkRe` 的 `(\d+)` 不限长度。`@@ -1,1 +1,99999999999999999999 @@` 时
`Atoi` 返回 `(MaxInt, ErrRange)`，错误被丢弃后 `start + cnt - 1` 整数下溢成
**end < start 的负区间**，下游按闭区间取行会取错或取空。
一段损坏（或恶意构造）的 diff 就能触发，且没有任何信号——这也是本仓
「所有 error 禁止 `_` 忽略」规则被违反的实际后果，不只是风格问题。
## 修法
两处：
1. **检查 `Atoi` 的 error**，越界即整块跳过（宁缺不错）。
2. **补加法溢出判据**：两个加数各自合法也可能在加法处溢出
   （`start = MaxInt` 解析成功、`cnt = 2` 也解析成功，但 `start+cnt-1` 越过 int）。
   判据写成减法 `cnt-1 > math.MaxInt-start`，避免判据自己溢出。
## 用例
新增 `diffx/hunk_overflow_test.go`：
1. **`TestHunkLinesOverflowSkipped`**——三条子用例：行数越界、起始行越界、
   加法溢出（两个加数各自合法）。断言 `m` 为空（整块跳过），并对任何残留区间
   断言 `end >= start` 且非负。
2. **`TestHunkLinesNormalRangesStillParsed`**（成对对照）——合法区间照常解析，
   且**边界但不溢出**的 `start=MaxInt, cnt=1 ⇒ [MaxInt, MaxInt]` 不得被误跳过
   （否则「一律跳过」也能让上一条绿）。
## 反向验证
退回旧实现（丢 error、无溢出判据），两条子用例红，其中一条复现的正是下溢：
```
--- FAIL: TestHunkLinesOverflowSkipped/行数越界
    hunk_overflow_test.go:48: 越界 hunk 应整块跳过，实得 map[a.go:[[1 9223372036854775807]]]
--- FAIL: TestHunkLinesOverflowSkipped/加法溢出（两个加数各自合法）
    hunk_overflow_test.go:40: a.go: 区间下溢 [9223372036854775807 -9223372036854775808]（end < start）
```
第二行就是 issue 描述的形态：`end` 变成了 `-9223372036854775808`。
## 验证
`go test ./...` 全绿。
关联 oagentkit/textx#32

### 修复(codeintel)：recvTypeName 识别泛型接收者——"Repo.Wrap" 不再退化为裸 "Wrap"（#36）

## 根因
`codeintel/callers.go` 的 `recvTypeName` 只认 `*ast.StarExpr` / `*ast.Ident` /
`*ast.SelectorExpr` 三支。泛型接收者在 AST 里不是这三者：单类型参数是
`*ast.IndexExpr`（`Repo[T]`），多类型参数是 `*ast.IndexListExpr`（`Pair[K, V]`），
落 default 返回 ""，于是 `funcDeclName` 退化成裸方法名。
`CallerRef.Caller` 的文档契约写的是「封闭函数（`Recv.Name` / `Name`）」
（callers.go:24）——接收者被静默丢弃，**两个不同泛型接收者的同名方法在调用方
归属上不可区分**。defs 侧不受影响（Recv 存的是源码文本切片），所以只有
callers 这一侧错，错得还不显眼。
## 修法
`recvTypeName` 补两个分支，都取 `.X` 递归——泛型实例化只影响类型实参，
不影响「方法属于哪个类型」这件事：
```go
case *ast.IndexExpr:
	return recvTypeName(t.X)
case *ast.IndexListExpr:
	return recvTypeName(t.X)
```
`.X` 递归而不是直接返回，是为了让 `*Repo[T]`（StarExpr→IndexExpr→Ident）、
`Repo[T]`（值接收者，IndexExpr 无 StarExpr 包裹）、`pkg.Repo[T]`
（IndexExpr→SelectorExpr）三种形态走同一条路径。
## 用例
新增 `codeintel/callers_generic_test.go`：
1. **`TestPreciseCallersGenericReceiver`**——判别场是「四个**同名** `Wrap`
   只有接收者形态不同，各自调用同一个 `Target`」：
   `*Repo[T]`（IndexExpr）、`*Pair[K, V]`（IndexListExpr）、`Val[T]`
   （值接收者）、`*Plain`（非泛型对照）。断言四种 Caller
   `Repo.Wrap` / `Pair.Wrap` / `Val.Wrap` / `Plain.Wrap` 各一条，
   且**不出现裸 `Wrap`**——裸名正是「接收者被丢弃」的具体形态。
2. **`TestPreciseCallersGenericReceiverCallee`**——泛型方法体内的方法调用
   照常解析：`Caller="Repo.Wrap"` 且 `Callee="r.Save"` 同时对。补接收者归属
   不该让 Callee 一起退化（两者走的是不同的分支）。
## 反向验证
退回修复（删掉两个 case）后，用例逐条复现 issue 里的症状：
```
缺 Caller="Repo.Wrap"（实得 map[Plain.Wrap:1 Wrap:3]）
缺 Caller="Pair.Wrap"（实得 map[Plain.Wrap:1 Wrap:3]）
缺 Caller="Val.Wrap"（实得 map[Plain.Wrap:1 Wrap:3]）
出现裸 Caller="Wrap" 3 次——接收者类型名被丢弃（实得 map[Plain.Wrap:1 Wrap:3]）
Caller 去重后 2 种，应为 4 种
Caller="Wrap"，应为 "Repo.Wrap"          ← Callee 用例
```
`Wrap:3` 就是 issue 复现里那条 `Caller="Wrap"`：三个泛型接收者塌成同一个
裸名，而**非泛型对照 `Plain.Wrap` 一直是对的**——所以缺陷看起来像
「泛型不参与归属」，实际是 `recvTypeName` 的穷举漏了两支。
## 影响面
`argus` 的 `impactview/symbols.go`（:79-101）是同款复制实现，有一模一样的缺陷，
随上游修复同步更新。
关联 oagentkit/textx#36

### 修复(diffx)：headerPath 先 unquote 再剥侧前缀，真实 git quoted 形态不再残留 b/（#35）

根因：git 的 quote_two 语义把**侧前缀与路径整体**加引号（`+++ "b/a\"b.go"`），
而 headerPath 是「先 TrimPrefix(side) 再查引号」。首字符是 `"` ⇒ 剥前缀永不命中，
unquote 后 `b/` 就跟着留在结果里。
不是边角情况：git 出厂 core.quotepath=true，**任何非 ASCII 文件名**都输出成
`+++ "b/\346\226\207\344\273\266.go"`。残留 b/ ⇒ 下游按真实仓库路径查 map 必落空
⇒ 该文件的 diff **静默丢失**（argus 的 fillFromRawDiff 实测是这个形态，
PrepareIncremental 还会因此永远判「未审过」、增量去重整体失效）。
修法：两种引号形态各判一次，而不是调换顺序——
- 引号**整体包住前缀+路径**（真实 git 形态）⇒ 先 unquote 再剥前缀；
- 引号只包路径本体（`+++ b/"a b.go"`，v0.12.0 注释假设的形态）⇒ 先剥前缀再 unquote。
  真实 git 不产生后者，但既有行为有用例覆盖，不能因为调换顺序把它弄坏。
抽 isQuoted 统一两处的判定形态，顺带消掉重复的 HasPrefix/HasSuffix 条件。
反向验证：把实现逐字退回 v0.12.0（先剥前缀→再查引号）后，
`+++ "b/\346\226\207\344\273\266.go"` 得到 `b/文件.go`（与 issue 描述逐字一致），
9 条子用例里 5 条红；恢复后全绿。
用例覆盖：引号内含侧前缀 / 非 ASCII 八进制转义 / --- 侧 a/ / 引号+行尾附加信息 /
引号+CRLF / 前缀在引号外（既有形态不回退）/ 裸路径 / --no-prefix / quoted 无前缀，
外加 DiffPath 端到端两条（含删除文件回退 --- 侧）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.35.2

- 文档(textutil)：两套 token 口径写明适用场景与约 2 倍量纲差，并用例钉住倍率（#30）

## 根因（口径断裂的库侧）
`EstTokens`（纯 rune，rune/3）与 `EstTokensCJK`（汉字 2 单位，units/3+1）在
**同一段中文文本上差约 2 倍**，而两者都在公开面上、都没有写明适用场景——
`EstTokens` 的文档只有「已知 rune 数时的 token 估算（向上取整）」一句。
后果是消费方各挑一个：`llm` 的预算记账用 CJK 口径，`promptx` 的段计量用纯 rune
口径（后者已由配套 PR 切正），同一条链上「组装时报告 800、发出去预算说 1600」，
预算闸门与成本看板一起失真。
这不是精度问题——**是量纲问题**：两种口径的分母不同，混用时比值就是错的，
而且估错不崩，只会静默挤掉内容或提前拒绝。
## 修法（只动文档与用例，不改行为）
- `EstTokens` / `EstTokensOf` 文档补「纯 rune 口径，对中文系统性低估约 2 倍」
  + **该用哪个**的对照表（ASCII / 含中文 / 需与 llm 对齐 / 只有 rune 计数）；
- `EstTokensCJK` 文档补「跨模块口径的唯一推荐值」与「短文本略偏大是刻意的取舍」；
- 行为一行未改——`EstTokens` 仍是 rune/3，`EstTokensCJK` 仍是 units/3+1，
  既有调用点零影响。
## 为什么要有用例
文档里写「约 2 倍」是散文，散文会漂：有人改了除数或 `+1`，注释照旧写着 2 倍。
既然跨模块预算记账靠的就是这个倍率关系，就把它钉成断言。
- `TestEstTokensOracleRatioOnPureCJK`：300/600/1500 个汉字上 CJK 口径 / 纯 rune
  口径的比值必须落在 1.8~2.4。区间而非等号（两函数各有取整与 +1，小样本有抖动），
  但「接近 2」与「接近 1」是口径分水岭，判得开；
- `TestEstTokensOracleAgreeOnASCII`：成对对照——纯 ASCII 上两口径只差取整与 +1，
  所以中文场景的 2 倍差**不能**用「反正估不准」糊过去；
- `TestEstTokensCJKRunesMatchesCJK`：`EstTokensCJKRunes` 与字符版同口径（它存在的
  理由是免物化字符串，不是另一套算法）。
## 反向验证（实测红）
把 `EstTokensCJK` 的 `if runeUnitsCJK(r) == 2 { units += 2 }` 改成 `units++`：
```
300 个汉字：纯 rune 口径 100、CJK 口径 101，比值 1.01 —— 文档声明约 2 倍；
比值落到 1 附近说明 CJK 口径被改回了纯 rune
```


## [v0.9.0] — 2026-11-06

- 文档(reportutil)：Normalize 补三档宿主迁移警示 + 新增 Normalize3 兼容钩子

v0.8.0 四档化（#20）语义正确，但 v0.7 三档宿主升级时有一处静默迁移坑
（argus 消费侧实测）：switch/if 形态的消费点只列 High/Medium/Low 分支时，
critical（v0.7 折进 high、v0.8 保留原值）会静默掉出所有分支——最严重的
意见落进「其余 → 兜底」，没有词表钉子测试的宿主抓不到这个回归。
- Normalize doc 补 ⚠️ 迁移警示（坑的形态、为什么测试抓不到、两条出路）
- 新增 Normalize3 显式兼容钩子：critical→high 折叠语义供暂不升四档刻度
  的宿主显式选择（升级路径：收编 critical 分支后切回 Normalize）
- TestNormalize3FoldsCritical：折叠正确性 + 越界 bool 语义 + 三档封闭
关联 oagentkit/textx#27
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


## [v0.8.0] — 2026-11-05

### 新增(reportutil)：severity 四档化——critical 独立顶格档（#20）

此前 critical/fatal/blocker 全部折进 high、Rank 刻度只有 3/2/1，四档宿主
（审批闸按档位裁决）被迫在消费侧保留 critical 特判残根，忘了特判就与
high 静默同档、顶格语义丢失。
- 新增 Critical 常量；Normalize/aliases/Rank/Higher/Valid 同步四档
- Rank 刻度 4/3/2/1：high/medium/low 相对序不变，仅顶格档上移
- P0-P3 别名按 4 档刻度取自然映射（P0→critical/P1→high/P2→medium/P3→low）
  ——P0 与 P1 之间不再空一档
- fatal/blocker/致命/阻断 归 critical（顶格语义：crash/release blocker）
- 新增 TestNormalizeOutputAlwaysInVocab：Normalize 输出恒属钉死词表，
  下游 switch/查表不需要第四分支特判
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.34.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.34.0` | `v0.34.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.34.0

oekit/pkg v0.34.1 含 StripCodeFence 语言标记修复（pkg#180）——本仓
textutil.StripCodeFence 委托上游，抬地板即收编（oagentkit/textx#21）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


- 格式(reportutil)：gofmt 对齐 severity 注释缩进

Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


## [v0.7.2] — 2026-11-04

### 重构(textutil)：围栏剥离委托 oekit pkg/jsonrepair.StripCodeFence——围栏语义单源上游（本包此前为逐字副本，多仓并存各自漂移）；deps 地板 pkg v0.31.2

- 9649258

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.31.0

oekit 基座发了新版本（pkg v0.31.0 / concurrency v0.23.0 / logx v0.8.0）⇒ 本仓的
依赖地板落后 ⇒ 抬到最新，让**下一次发版**不再带出落后地板（打 tag 时刻的地板
必须是当时的最新——`verify_tag_floor` / `release.py doctor` 都在查这条）。
兼容性实测：本仓只用这些基座包的少量 API ⇒ go build / go vet / go test -race
全绿，**零行为差异**；go 指令未被顶起（本仓的 go 地板不动）。


## [v0.7.1] — 2026-10-26

- 杂务(deps)：依赖地板追平上游本轮新版本——oekit/pkg v0.28.0

v0.7.0 打 tag 时本仓 go.mod 钉的是 oekit/pkg v0.20.0，而那时上游最新已是 v0.28.0
⇒ 该 tag 的「发版时刻地板时效」不达标（matrix-tools 的 Release floor 门禁判红）。
tag 不可重打 ⇒ 只能靠后续版本补齐。本版只抬基座地板，不改任何行为：
- github.com/oekit/pkg v0.20.0 → v0.28.0


## [v0.7.0] — 2026-10-26

### 新增(codeintel)：PreciseCallers 调用位精化——token 候选 + AST 封闭函数/限定名

- 与 GoCallers 同候选源（calls 表，定义行剔除），AST 二次核实只减不增：
  排除非调用位、补 Caller（Recv.Name/Name，包级初始化记 "(package init)"）
  与 Callee（pkg.F / T.M / F）
- 零磁盘 IO：候选文件源码建索引期已驻留（fileEntry.src），内存重解析；
  查询侧并发安全（不写 Index 字段）
- 边界如实声明：无类型解析——同名异接收者方法全命中、接口分派不可见，
  非 SSA 精确调用图
- 对照测试钉死与 GoCallers 的同源契约（候选集一致，精化只减不增）

## [v0.6.2] — 2026-10-21

- 杂务(deps)：依赖地板追平上游本轮新版本——oekit/pkg v0.20.0

## 下游要做什么
**`go mod tidy`**。地板抬高对下游是隐式 breaking：不跑就报
`updates to go.mod needed`，且报错不提真正原因（**不是本仓的 API 变了**）。
本仓**自身代码零改动**——只看本仓的 diff 看不出这是一次地板抬高。
## 抬了哪几块、为什么无行为差异
**`github.com/oekit/pkg` v0.18.0 → v0.20.0**
上游 diff 只动了 5 个包：
- `errors`：**纯增量**——新增 `Errorf`（格式化 + `%w` 包装，nil-safe）。
  `New`/`As`/`Is`/`Unwrap`/`Wrap` 是同型透传，一字未动。
- `httpjson`：**退避溢出修复**——旧写法 `base << (attempt-1)` 在 attempt 较大时
  int64 溢出成负数，负数绕过 `MaxDelay` 封顶，`time.After(负数)` 立刻返回
  ⇒ **该轮退避彻底消失**。改为乘法 + 饱和封顶。正常 attempt 数（1..20）下
  结果**逐字相同**，差别只在溢出的病态路径。
- `urlguard`：**纯增量**——新增 `WithExactHosts`，未设置时行为与既有完全一致。
- `stringx`：**仅注释**（补 `TruncEllipsis` 的 n 语义说明）。
- `pathx`：新增包（`SanitizeRel` 等）。
**本仓实际 import 的 `oekit/pkg` 子包：encoding mathx stringx **
与上游改动相交的：**stringx**
## 门禁
```
go build / vet / test -race   ✅
gofmt -l .                    ✅ 空
```

- 杂务(deps)：oekit 依赖地板抬到 v0.18.0

oekit 姊妹矩阵的依赖地板对齐到最新：
- github.com/oekit/pkg        v0.17.0 → v0.18.0
- github.com/oekit/concurrency v0.17.1 → v0.18.0
- github.com/oekit/logx       已是最新 v0.7.1，不动
oekit v0.18.0 的两个发布都是**纯增量**，无破坏性变更：
- pkg：jsonrepair 补抽数组原语 ExtractArray；
- concurrency：新增 `DoValue[T]`（带返回值的重试），`Do` 改为委托给它——
  退避序列、抖动、MaxDelay 封顶、DelayHint 优先、Retryable 门控、ctx 取消
  **只有一份实现**（此前这类调用方只能自己重写一遍退避，且常丢掉 DelayHint 语义）。
依据 oagentkit/matrix-tools#44 的还债流程：依赖地板对齐到发版时刻的最新。
本仓本轮不发 tag（不在发版集内），地板在 main 上就位，下次发版自然带上。


- 文档(AGENTS)：在「版本与发版」小节内补「发版顺序」指针

textx 是 13 仓里唯一已有「### 版本与发版」小节的仓，本次**合并进那一节**
（新增 #### 发版顺序 子小节），不并排出第二个同级小节。
13 个业务仓的 AGENTS.md 此前对发版顺序零覆盖（只有 textx 有个
「### 版本与发版」标题，但里面只讲 SemVer 与 module 路径），
发版顺序只写在 org 规则仓的 .github/CONTRIBUTING.md 里，单仓读者看不到。
本次只加**指针 + 本仓相关提醒**，runbook 本体保持**单一副本**
（CONTRIBUTING §发版），避免 13 份副本各自漂移。
覆盖四条：
- CHANGELOG.md 由 matrix-tools/scripts/gen_changelogs.py 从 git 历史生成，不要手改
- tag 必须落在 CHANGELOG 提交之后（下游 go get 拿到的是 tag 快照）
- 警告：无参重生成会吞掉待发版段，--next-version 是唯一能产出待发版段的开关
- 本仓相关提醒（见正文）


## [v0.6.1] — 2026-10-20

### 修复(go)：tier0 基础包地板降到 go 1.24.0，CI go-version 同步到 1.24

本仓是 tier0 基础包（零重量级第三方地板，可被零依赖核心安全依赖），
但 go 指令声明的是 1.26.0——地板被无谓抬高，把 Go 1.24 的用户挡在门外。
## 依据
**依赖链全是 1.24 的包**：本仓唯一依赖 <base>（go 1.24.0），
依赖链上没有任何要求更高版本的包。
**代码本身兼容 1.24**：用真实 go1.24.0 工具链（`GOTOOLCHAIN=go1.24.0`）
build + test 全绿——不是推断，是实跑。
**门槛是 go 指令，不是 toolchain**（编译器实证）：
- `go 1.28.0` → 被拒：`go.mod requires go >= 1.28.0 (running go 1.27.1; GOTOOLCHAIN=local)`
- `go 1.24.0` + `toolchain go1.28.0` → 通过
## toolchain 行的取舍：删掉
toolchain **不构成门槛**（上面已实证），但 `toolchain go1.27.2` 会让 `go` 命令
**自动下载** 1.27.2，与「最低支持版本是 1.24」的精神相悖——用户以为自己用
1.24 在编译，工具链却被悄悄换成了 1.27.2。故删除该行。
这也与基座 org 的做法一致：oekit 的 pkg / concurrency / core / logx / metrics /
kitx 六个基础仓一律是 `go 1.24.0` + **无 toolchain 行**。
## 改动
- `go.mod`：`go 1.26.0` → `go 1.24.0`；删 `toolchain go1.27.2`
- `.github/workflows/ci.yml`：`go-version: '1.26'` → `'1.24'`
CI 的 go-version 与 go.mod 的 go 指令**成对**——这是跨层通用纪律，不因本次
降级而放松。CI 用高版本构建、go.mod 承诺低版本时，CI 全绿但用户按最低版本
编译失败，门禁绿了而承诺没兑现。
## 未受影响
- `require` 段（依赖地板钉）**未动**，`go mod tidy -diff` 零差异、go.sum 未变
- 内部 require 版本不变 ⇒ 不影响任何下游的 MVS
- 对外产物（versions.json / llms.txt）不记录 go 版本，无需刷新
## 验证
- `GOTOOLCHAIN=go1.24.0 go build ./...` → exit 0
- `GOTOOLCHAIN=go1.24.0 go test ./...` → 全绿
- `go mod tidy -diff` → 零差异
门禁见 oagentkit/matrix-tools PR：`scripts/verify_go_floor.py`
（tier0 必须 1.24.x + CI go-version 与 go.mod 成对，判据独立不复用生成器）。

### 修复(agents)：审计日志归属改为 obs/audit（guardx/audit 已迁出）

AGENTS.md 的「能力 → 包」映射表把审计日志指向 github.com/oagentkit/guardx/audit，
但该包已于 guardx v0.7.0 迁出（现为 github.com/oagentkit/obs/audit），不存在。
AGENTS.md 是 AI Agent 最常读的指引文件，照着 import 会 module not found。
本仓代码并未 import guardx/audit（go.mod 无 guardx 依赖），是纯文档错误归属。
按同表既有用法补注迁出说明（原 runtime/breaker 行同款写法）。
发现途径：oagentkit/.github 的 Matrix docs drift 门禁
(scan_stale_refs.py) —— 它同时抓出了这条真 bug 与三处误报，
误报部分已在 oagentkit/matrix-tools#(下一 PR) 修掉。

## [v0.6.0] — 2026-10-19

### 新增(textutil)：token 折算系数可配 + 检索用词元切分原语

修 #3 与 #4。
一、EstTokensCJK 的折算系数可配（#3）
- CJKRatio{CJKCharsPerToken, ASCIICharsPerToken} + DefaultCJKRatio()（CJK 2 / ASCII 4）
- EstTokensWithRatio(s, r) / EstTokensWithRounding(s, r, mode)
- 取整方向**参数化**：RoundingSegment（逐段，默认）/ RoundingTotal（总量）
  两者在混合文本上差系统性（"中a中a中a中a"：8 vs 3）
- 非法系数回退默认，不 panic
- EstTokensCJK 签名与行为**保持不变**（老调用点不受影响）
为什么值得单独做：EstTokensCJK 是「单位数/3+1」写死折算，折出来 ≈ CJK 1.5 字/token、
ASCII 3 字符/token，与 octop 口径（CJK 2 字/token、ASCII 4 字符/token）差约 1.7 倍。
预算类场景估错不崩，但会**静默挤掉**别的内容（1500 token 预算能塞的内容差近四成）。
二、Tokens：CJK 逐字 + 拉丁按词切（#4）
- Tokens(s) []string：汉字/假名/谚文逐字成词元，拉丁数字按空白与标点切词
- TokensJoined(s)：索引侧（入库前先切成空格分隔的词元串）
- FTS5Query(s)：查询侧，每个词元加引号 → FTS5 的 AND/OR/NOT/NEAR 降回字面量，
  任意用户输入都不构成语法错误、也不会被当成 NOT 条件
- 语义边界写进 godoc：词的合集、不是连续子串；不支持短语检索；
  与 BigramSet 并存不互相替代（阈值是按词元口径标定的，换二元组口径会翻转判定）
为什么需要：FTS5 的 unicode61 把连续汉字当**一个词元**，「磁盘」与「磁盘长期偏小」
永不相等 → 0 命中，且**静默**返回空集（用户看到的是「库里没有这条」）。

## [v0.5.0] — 2026-10-19

- 杂务(deps)：依赖地板对齐远端最新（pkg v0.15.1）

matrix-tools 的 verify_dep_floors.py 首次全矩阵扫描查出：43 条第一方依赖里
28 条落后，横跨 11 个仓；本仓是其中之一。
所升版本与本仓原钉版本相比源码零改动，逐版实测确认：
- textx v0.3.0→v0.4.0 / obs v0.4.1→v0.5.0 / runtime v0.5.0→v0.6.0 /
  mcpkit v0.5.1→v0.6.0  全树逐字节相同（diff -rq 退出码 0）
- oekit/pkg v0.14.0→v0.15.1  仅新增 urlguard 包（纯标准库，pkg 的 go.mod
  连 require 块都没有，零新增三方依赖）
- oekit/concurrency v0.17.0→v0.17.1  仅三个文档文件
- oekit/logx v0.7.0→v0.7.1  仅 CI 配置与文档
无 API 变更、无兼容风险。
本地门禁：go mod tidy -diff 无输出 / go build / go vet / gofmt / go test -race 全通过。


## [v0.4.0] — 2026-10-18

- 与 v0.3.0 相比无代码差异（版本号/打包变更）

## [v0.3.0] — 2026-10-18

### 新增：textx 仓建立——文本/差异/会话/报告纯函数集（6 包）

从 agentkit 单仓切出 tier0 基础层模块，module 路径 github.com/oagentkit/textx。
收编 6 个包：
- textutil     按行边界增量切片，凑片不跨行
- diffx        unified diff 解析纯函数
- codeintel    轻量代码符号索引
- compact      会话压缩策略面（阈值/熔断/token 三轨判定）
- conversation 多轮会话历史原语（滚动窗口切分/历史渲染）
- reportutil   评审报告后处理（severity/sampling/stats/Fingerprint）
外部依赖仅 github.com/oekit/pkg（stringx/encoding/mathx），无矩阵内依赖。
门禁：go build / go vet / go test -race 6 包全绿，gofmt 干净。

### 修复(agents)：熔断归属改为上游，runtime/breaker 已退役

`AGENTS.md` 的「明确不属于本仓」表仍把熔断归给
`github.com/oagentkit/runtime/breaker`，标注「待退役到 oekit/concurrency/breaker」。
但 `runtime` 仓已于 v0.3.0 **移除**该包 —— 不是「待退役」，是已经退役了。
`AGENTS.md` 是 AI Agent 读得最多的文件。Agent 照着这行去 import 会拿到
module not found，而表格里其它行都合法，整张表看不出异常。
改为指向真实存在的上游包，并标明退役版本：
    | 熔断 | `github.com/oekit/concurrency/breaker`（`runtime/breaker` 已于 runtime v0.3.0 退役） |
配套门禁：matrix-tools 的 `scan_stale_refs.py` 会扫出这类「看起来合法但
包已不存在」的引用，已接入 org CI。

### 修复：补回 go.sum（搬移工作区时遗漏，导致 CI 门禁 missing go.sum entry）

- 9d4fa38

- 杂务(deps)：oekit 依赖升级

pkg v0.13.0→v0.14.0
姊妹矩阵 oekit 的依赖地板此前被漏掉（上一轮只扫了 oagentkit 内部依赖），本次一并对齐到最新。
升级前已确认 oekit/concurrency v0.13.1..v0.16.0 的 8 个提交全是 feat/docs/chore，
无 breaking/remove 标记。其中 #28 订正了 `WithCooldown(0)` 的语义——
即 llms.txt 里警告过的那个陷阱，升上去正好拿到修正后的行为。
go.sum 的 h1 取自 sumdb，仅就地替换目标 mod 的两行、其余行不动。

- 杂务(deps)：oekit 三模块升至最新（pkg v0.13.0 / concurrency v0.12.0 / logx v0.7.0）

拿到上游新增能力：
- concurrency #22 RetryableWithHeaders：403 头感知判定（次级限流 / 主限流耗尽）
- concurrency #23 FanInLimit：受限并发扇出
- concurrency #24 WithTokenClock、#21 Lockout（keyed lockout/penalty）
- logx #12 TraceHandler：给裸 slog.Handler 注入 trace_id
破坏性变更核对（均无影响）：
- logx v0.7.0 ParseLogLevel 签名改为 (Level, error) —— 我们未使用该函数
- concurrency v0.9.0 的 Slot.Panicked 废弃 —— rag 已迁到 Slot.Err + errors.As
门禁：go build / go vet / go test -race 全绿。


- CI：接入 org 共享门禁（规则本体在 oagentkit/.github）
