package offload

// 写入侧自检（textx#133）：占位文本的**产出点**必须自检——非法 Ref.Path 产出的
// 文本 Parse 必拒（坏串还会跨轮复用逐轮存续，对账/审计静默漏条目）。
//
// 这里钉住两件事：
//  1. 往返性质：合法输入域内 Render 的产物必能被 Parse 收回；
//  2. 双出口：RenderValid 给出可判定结论（不满足即不产出文本），
//     而 Render 的既有语义与输出逐字不变（不静默改行为）。

import (
	"strings"
	"testing"
)

// TestRenderOutputUnchanged 钉住 Render 的既有输出逐字节不变（改前原样）——
// 新增能力走加法，不改既有导出函数的语义。
func TestRenderOutputUnchanged(t *testing.T) {
	want := "[外置对象 kind=image id=abcdef012345 path=blobs/ab/abcdef0123456789.png" +
		" bytes=20480 mime=image/png] " + DefaultRetrieveHint
	if got := Render(ref(), ""); got != want {
		t.Fatalf("Render 输出漂移:\n got %q\nwant %q", got, want)
	}
}

// TestRenderRoundTripProperty 往返性质测试：合法输入域内（Path 过 validRelPath
// 且 kind/id 非空），Render 的产物**必须**能被 Parse 收回，且字段逐字相符。
//
// 「合法输入域」的定义即写入侧自检的前置条件（RenderValid 的判据同源）——
// 自检判据与 Parse 的收下判据必须同源，否则自检就是另一套口径。
func TestRenderRoundTripProperty(t *testing.T) {
	hashPath, err := StorePath("abcdef0123456789abcdef0123456789", ".png")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		r    Ref
		hint string
	}{
		{"标准形态", ref(), ""},
		{"StorePath 产出的键", Ref{Kind: "image", ID: "abcdef012345", Path: hashPath, Bytes: 20480, MimeType: "image/png"}, ""},
		{"无 mime", Ref{Kind: "image", ID: "abcdef012345", Path: "blobs/ab/abcdef0123456789.png", Bytes: 1}, ""},
		{"带空格的自定义指引", ref(), "取回入口 srv-beta://blob-alpha 与对象存储"},
		{"kind 含空格（转义往返）", Ref{Kind: "image large", ID: "abcdef012345", Path: "blobs/ab/x.png", Bytes: 3, MimeType: "image/png"}, ""},
		{"路径含点段与短横线", Ref{Kind: "doc", ID: "abc123", Path: "blobs/ab/a.b-c_d.png", Bytes: 7}, ""},
	}
	for _, c := range cases {
		out, ok := RenderValid(c.r, c.hint)
		if !ok {
			t.Fatalf("%s: 合法输入应通过写入侧自检", c.name)
		}
		got, parsed := Parse(out)
		if !parsed {
			t.Fatalf("%s: Render 产物必须能被 Parse 收回: %q", c.name, out)
		}
		if got != c.r {
			t.Fatalf("%s: 往返字段不符: %+v vs %+v", c.name, got, c.r)
		}
		// Render 与 RenderValid 的文本必须逐字节相同（同一份实现）。
		if Render(c.r, c.hint) != out {
			t.Fatalf("%s: 两条出口的文本应逐字节相同", c.name)
		}
	}
}

// TestRenderValidRejectsIllegalPath 非法路径必须被判红（双出口的判定面）：
// 含空格的路径、路径穿越、绝对路径、点段、非法字符集。
func TestRenderValidRejectsIllegalPath(t *testing.T) {
	bad := []struct {
		name, path string
	}{
		{"含空格", "blobs/a b/x.png"},
		{"路径穿越", "../x.png"},
		{"绝对路径", "/blobs/x.png"},
		{"点段", "blobs/./x.png"},
		{"父点段", "blobs/../x.png"},
		{"非法字符集", "blobs/x%.png"},
		{"空路径", ""},
	}
	for _, c := range bad {
		r := ref()
		r.Path = c.path
		out, ok := RenderValid(r, "")
		if ok {
			t.Fatalf("%s（path=%q）应被判红", c.name, c.path)
		}
		if out != "" {
			t.Fatalf("%s：判红时不应产出任何文本，得到 %q", c.name, out)
		}
		// Render 的既有语义不变：仍原样渲染（不静默改行为），但产物 Parse 必拒。
		rendered := Render(r, "")
		if rendered == "" {
			t.Fatalf("%s：Render 应保持既有语义（仍产出文本）", c.name)
		}
		if _, parsed := Parse(rendered); parsed {
			t.Fatalf("%s（path=%q）：非法路径的产物不应被 Parse 接受", c.name, c.path)
		}
	}
}

// TestRenderValidRejectsEmptyKindOrID 自检还要覆盖 Parse 的字段齐全要求：
// kind/id 为空时 Parse 必拒 ⇒ 自检同样判红。
func TestRenderValidRejectsEmptyKindOrID(t *testing.T) {
	r := ref()
	r.Kind = ""
	if _, ok := RenderValid(r, ""); ok {
		t.Fatal("空 kind 应被判红")
	}
	r = ref()
	r.ID = ""
	if _, ok := RenderValid(r, ""); ok {
		t.Fatal("空 id 应被判红")
	}
}

// TestRenderValidKeepsRenderSemantics 判红时 Render 本身**不拒绝**——
// 输出逐字不变，既有消费方不受影响（新增能力走加法，不改既有语义）。
func TestRenderValidKeepsRenderSemantics(t *testing.T) {
	r := ref()
	r.Path = "blobs/a b/x.png"
	if _, ok := RenderValid(r, ""); ok {
		t.Fatal("非法路径应被判红")
	}
	got := Render(r, "")
	if !strings.Contains(got, "path=blobs/a b/x.png") {
		t.Fatalf("Render 应保持原样渲染既有语义: %q", got)
	}
}
