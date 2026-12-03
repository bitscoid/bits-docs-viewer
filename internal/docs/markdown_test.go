package docs

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	cases := []struct {
		name, md, want string
	}{
		{"heading", "# Judul", "<h1 id=\"judul\">Judul</h1>"},
		{"setext", "Judul\n=====", "<h1 id=\"judul\">Judul</h1>"},
		{"bold+code", "a **b** `c <x>`", "<p>a <strong>b</strong> <code>c &lt;x&gt;</code></p>"},
		{"link", "[BITS](https://bits.id)", "<p><a href=\"https://bits.id\">BITS</a></p>"},
		{"escape", "<script>alert(1)</script>", "<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>"},
		{"fence", "```go\nfmt.Println(`a`)\n```", "<pre><code class=\"language-go\">fmt.Println(`a`)</code></pre>"},
		{"quote", "> halo", "<blockquote><p>halo</p></blockquote>"},
		{"table", "| A | B |\n|---|---|\n| 1 | 2 |", "<div class=\"tbl\"><table><thead><tr><th>A</th><th>B</th></tr></thead><tbody><tr><td>1</td><td>2</td></tr></tbody></table></div>"},
		{"nested list", "- a\n  - b\n- c", "<ul><li>a<ul><li>b</li></ul></li><li>c</li></ul>"},
		{"ol", "1. satu\n2. dua", "<ol><li>satu</li><li>dua</li></ol>"},
		{"strike", "~~gone~~", "<p><del>gone</del></p>"},
		{"hr", "---", "<hr>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Render(tc.md)
			if got != tc.want {
				t.Errorf("Render(%q)\n got %q\nwant %q", tc.md, got, tc.want)
			}
		})
	}
}

func TestHeadings(t *testing.T) {
	got := Headings("# Satu\n\ntext\n\n## Dua\n\n### Tiga")
	if len(got) != 3 {
		t.Fatalf("got %d headings, want 3: %+v", len(got), got)
	}
	if got[0].ID != "satu" || got[1].Level != 2 || got[2].ID != "tiga" {
		t.Errorf("unexpected headings: %+v", got)
	}
}

func TestTitle(t *testing.T) {
	if got := Title("# **APIs** Guide\n\nx"); got != "APIs Guide" {
		t.Errorf("Title = %q", got)
	}
}

func TestRenderNoPanic(t *testing.T) {
	// hammer the parser with hostile input
	for _, md := range []string{
		"```unclosed",
		"| a |\n| - |\n| 1 ",
		"- lone",
		"> only quote",
		"```\n```\n```",
		"**a",
		strings.Repeat("- x\n", 500),
	} {
		if out := Render(md); len(out) == 0 && !strings.Contains(md, "```") {
			t.Errorf("Render(%q) kosong", md)
		}
	}
}
