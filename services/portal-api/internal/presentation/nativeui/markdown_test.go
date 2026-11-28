package nativeui

import (
	"strings"
	"testing"
)

func TestArticleBlocksRichMarkdownAndXSSSafety(t *testing.T) {
	md := strings.Join([]string{
		"## Bagian Utama",
		"### Sub Bagian",
		"Paragraf **tebal**, *miring*, `kode`, dan [Unduh PDF](/api/v1/media/asset-123/content).",
		"> Kutipan penting **wajib** dibaca.",
		"- Butir satu",
		"- Butir dua",
		"1. Langkah pertama",
		"2. Langkah kedua",
		"| Kolom A | Kolom B |",
		"| --- | --- |",
		"| Nilai 1 | Nilai 2 |",
		"---",
		"```",
		"fmt.Println(\"<script>x</script>\")",
		"```",
		"<script>alert(1)</script> [Klik](javascript:alert(1))",
	}, "\n")

	blocks := articleBlocks(md)
	if len(blocks) < 10 {
		t.Fatalf("expected >= 10 blocks, got %d", len(blocks))
	}
	headings := articleHeadings(blocks)
	if len(headings) != 1 || headings[0].ID != "bagian-1" {
		t.Fatalf("unexpected TOC headings: %+v", headings)
	}
	var joined, htmlOnly strings.Builder
	for _, b := range blocks {
		joined.WriteString(b.Kind + ":" + b.Text + "|" + string(b.HTML) + "\n")
		htmlOnly.WriteString(string(b.HTML) + "\n")
	}
	out := joined.String()
	renderedHTML := htmlOnly.String()
	for _, want := range []string{
		"subheading:Sub Bagian",
		"<strong>tebal</strong>",
		"<em>miring</em>",
		"<code>kode</code>",
		`<a href="/preview/media/asset-123">Unduh PDF</a>`,
		"quote:",
		"ul:|<li>Butir satu</li><li>Butir dua</li>",
		"ol:|<li>Langkah pertama</li><li>Langkah kedua</li>",
		"table:|<thead><tr><th>Kolom A</th><th>Kolom B</th></tr></thead><tbody><tr><td>Nilai 1</td><td>Nilai 2</td></tr></tbody>",
		"hr:",
		"code:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected rendered blocks to contain %q, got:\n%s", want, out)
		}
	}
	if strings.Contains(renderedHTML, "<script>") {
		t.Errorf("raw script tag was not escaped:\n%s", renderedHTML)
	}
	if strings.Contains(renderedHTML, "javascript:alert") {
		t.Errorf("javascript: URI was not stripped:\n%s", renderedHTML)
	}
}
