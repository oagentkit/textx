package codeintel

// langcap_test.go —— 语言×能力矩阵（#107）：派生面与族并集的确定性、
// 描述口径派生、声明面↔执行面防漂移等值断言。

import "testing"

// TestLangcapDerivedFromFamilies 可由族派生的能力面必须等于族并集（真单源：
// 改族即改面，不两处手抄）。
func TestLangcapDerivedFromFamilies(t *testing.T) {
	wantScan := concatExts(ShellExts, SQLExts, PyExts, JSTSExts, VueExts, YAMLExts, HelmExts, RustExts, JVMExts, CExts)
	assertSameSet(t, "ScanExts", ScanExts, wantScan)

	wantFuncDiff := concatExts(ShellExts, PyExts, RustExts, JSTSExts)
	assertSameSet(t, "FuncDiffExts", FuncDiffExts, wantFuncDiff)
}

// TestLangcapIndependentChunkFace ChunkExts 是刻意独立的语义分块历史面——
// 不与任何族并集 accidentally 相等（若未来有意并族，改本测试并写明理由）。
func TestLangcapIndependentChunkFace(t *testing.T) {
	assertSameSet(t, "ChunkExts", ChunkExts, concatExts(GoExts, []string{
		".md", ".js", ".ts", ".jsx", ".tsx", ".py", ".java", ".rs", ".c", ".cc",
		".cpp", ".h", ".hpp", ".rb", ".php", ".cs", ".kt", ".swift", ".scala",
		".sh", ".sql", ".yaml", ".yml", ".toml", ".proto", ".vue",
	}))
}

// TestPolySymbolExtsMatchesExecution 声明面（PolySymbolExts）与执行面
// （polyglot polyExts 的键）等值——扩面漏一边即红（防漂移门禁）。
func TestPolySymbolExtsMatchesExecution(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range PolySymbolExts {
		if _, ok := polyExts[e]; !ok {
			t.Fatalf("PolySymbolExts 声明 %q 不在执行面 polyExts 内", e)
		}
		seen[e] = true
	}
	for k := range polyExts {
		if !seen[k] {
			t.Fatalf("执行面 polyExts 的 %q 未在 PolySymbolExts 声明", k)
		}
	}
}

// TestLangcapVueYamlHelmFaces 语言×能力矩阵的新面（textx#134）：
// Vue SFC 与 YAML·Helm 进词法扫描面，但**不进函数级 diff 面**，
// 且 Helm 命名模板（.tpl）**不进语义分块面**——
// 命名模板语义与 YAML 不同（插值 + define/include 命名空间）。
//
// 为何要单独用例钉住：“收录到 ScanExts”本身容易被以为
// “无关的扩面”而遗漏，而本例钉住的是**面之间的差异**：
// 扫描面 ⊂ 函数级 diff 面 ⊆ 语义分块面。
func TestLangcapVueYamlHelmFaces(t *testing.T) {
	// 进扫描面：三个新扩展名都在集内。
	for _, e := range []string{".vue", ".yaml", ".yml", ".tpl"} {
		if !HasExt(ScanExts, e) {
			t.Fatalf("ScanExts 应含 %q（收录 Vue SFC / YAML / Helm 命名模板）", e)
		}
	}
	// 不进函数级 diff 面：SFC 单文件多个脚本块、YAML/Helm 无函数体，
	// 强行入面会让函数级 diff 的解析器去解一个不存在的结构。
	for _, e := range []string{".vue", ".yaml", ".yml", ".tpl"} {
		if HasExt(FuncDiffExts, e) {
			t.Fatalf("FuncDiffExts 不应含 %q（无函数体面）", e)
		}
	}
	// Helm 命名模板不进语义分块面：插值 + define/include 命名空间与 YAML 语义不同。
	if HasExt(ChunkExts, ".tpl") {
		t.Fatal("ChunkExts 不应含 .tpl（Helm 命名模板语义与 YAML 不同）")
	}
	// 既有语义分块面不变：.vue / .yaml / .yml 原本就在 ChunkExts 内。
	for _, e := range []string{".vue", ".yaml", ".yml"} {
		if !HasExt(ChunkExts, e) {
			t.Fatalf("ChunkExts 应保留 %q（既有分块面不应被本次变更改动）", e)
		}
	}
	// 展示名：.tpl 必须有登记名（否则描述面会静默透出扩展名本身。
	if got := LangsOf([]string{".tpl"}); len(got) != 1 || got[0] != "Helm" {
		t.Fatalf("LangsOf(.tpl)=%v, want [Helm]", got)
	}
}

// TestLangsOfJoinLangs 描述口径派生：去重保序、未知扩展名原样透出。
func TestLangsOfJoinLangs(t *testing.T) {
	langs := LangsOf([]string{".go", ".py", ".pyw", ".js", ".unknownext"})
	want := []string{"Go", "Python", "JavaScript", ".unknownext"}
	if len(langs) != len(want) {
		t.Fatalf("LangsOf=%v, want %v", langs, want)
	}
	for i := range want {
		if langs[i] != want[i] {
			t.Fatalf("LangsOf[%d]=%q, want %q（全量 %v）", i, langs[i], want[i], langs)
		}
	}
	if got := JoinLangs([]string{".go", ".py"}); got != "Go/Python" {
		t.Fatalf("JoinLangs=%q, want Go/Python", got)
	}
}

// TestHasExt 成员判定。
func TestHasExt(t *testing.T) {
	if !HasExt(FuncDiffExts, ".sh") || HasExt(FuncDiffExts, ".go") {
		t.Fatalf("FuncDiffExts 成员判定错: %v", FuncDiffExts)
	}
}

// TestPreciseEdgeLangs typed 边覆盖语言声明非空且含 Go。
func TestPreciseEdgeLangs(t *testing.T) {
	if len(PreciseEdgeLangs) == 0 || !HasExt(PreciseEdgeLangs, "Go") {
		t.Fatalf("PreciseEdgeLangs 应含 Go: %v", PreciseEdgeLangs)
	}
}

func assertSameSet(t *testing.T, name string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s 长度 %d != %d\ngot  %v\nwant %v", name, len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s[%d]=%q, want %q（全量 got %v / want %v）", name, i, got[i], want[i], got, want)
		}
	}
}
