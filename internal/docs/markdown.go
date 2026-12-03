// Package docs indexes and renders markdown documents under a root directory.
package docs

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

// Heading is a document heading used for the table of contents.
type Heading struct {
	Level int
	Text  string
	ID    string
}

var (
	fenceRe    = regexp.MustCompile("^`{3,}\\s*([A-Za-z0-9_+-]*)\\s*$")
	headingRe  = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	hrRe       = regexp.MustCompile(`^(\*{3,}|-{3,}|_{3,})$`)
	setextRe   = regexp.MustCompile(`^(=+|-+)$`)
	tableSepRe = regexp.MustCompile(`^\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?$`)
	listItemRe = regexp.MustCompile(`^(\s*)([-*+]|\d+\.)\s+(\S.*)$`)
	langRe     = regexp.MustCompile(`^[A-Za-z0-9_+-]+$`)
	nonSlugRe  = regexp.MustCompile(`[^a-z0-9]+`)
	inlineRe   = regexp.MustCompile("`[^`]+`|\\*\\*[^*]+\\*\\*|\\*[^*\\s][^*]*\\*|~~[^~]+~~|\\[([^\\]]+)\\]\\(([^)\\s]+)\\)")
	linkRe     = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	codeRe     = regexp.MustCompile("`[^`]*`")
)

type block struct {
	kind  string
	lines []string
	rows  [][]string // table rows (header first)
	lang  string
	align []string
}

// Render converts markdown source to a sanitized HTML fragment. Supports ATX
// and setext headings, paragraphs, blockquotes, fenced code blocks, thematic
// breaks, GFM tables and nested lists, plus inline code/bold/italic/
// strikethrough/links. Raw HTML is escaped, never passed through.
func Render(md string) string {
	var b strings.Builder
	for _, blk := range parseBlocks(md) {
		renderBlock(&b, blk)
	}
	return b.String()
}

// Headings extracts ATX headings for the table of contents.
func Headings(md string) []Heading {
	var out []Heading
	for _, ln := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(ln)
		if m := headingRe.FindStringSubmatch(trimmed); m != nil {
			text := strings.TrimSpace(m[2])
			out = append(out, Heading{Level: len(m[1]), Text: text, ID: slug(text)})
		}
	}
	return out
}

func parseBlocks(md string) []block {
	raw := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var blocks []block
	var para []string
	var code []string
	var codeLang string
	inCode := false

	flush := func() {
		if len(para) > 0 {
			blocks = append(blocks, block{kind: "para", lines: para})
			para = nil
		}
	}

	for i := 0; i < len(raw); i++ {
		line := raw[i]

		if inCode {
			if fenceRe.MatchString(strings.TrimLeft(line, " \t")) {
				blocks = append(blocks, block{kind: "code", lines: code, lang: codeLang})
				code, codeLang, inCode = nil, "", false
			} else {
				code = append(code, line)
			}
			continue
		}

		if m := fenceRe.FindStringSubmatch(strings.TrimLeft(line, " \t")); m != nil {
			flush()
			code, codeLang, inCode = nil, strings.TrimSpace(m[1]), true
			continue
		}

		trimmed := strings.TrimSpace(line)

		// setext heading under a paragraph
		if len(para) > 0 && setextRe.MatchString(trimmed) {
			kind := "h2"
			if trimmed[0] == '=' {
				kind = "h1"
			}
			blocks = append(blocks, block{kind: kind, lines: []string{strings.Join(para, " ")}})
			para = nil
			continue
		}

		if trimmed == "" {
			flush()
			continue
		}

		if m := headingRe.FindStringSubmatch(trimmed); m != nil {
			flush()
			blocks = append(blocks, block{kind: "h" + strconv.Itoa(len(m[1])), lines: []string{strings.TrimSpace(m[2])}})
			continue
		}

		if hrRe.MatchString(trimmed) {
			flush()
			blocks = append(blocks, block{kind: "hr"})
			continue
		}

		if strings.HasPrefix(trimmed, ">") {
			flush()
			var q []string
			for i < len(raw) {
				t := strings.TrimSpace(raw[i])
				if !strings.HasPrefix(t, ">") {
					break
				}
				body := t[1:]
				if len(body) > 0 && body[0] == ' ' {
					body = body[1:]
				}
				q = append(q, body)
				i++
			}
			blocks = append(blocks, block{kind: "quote", lines: q})
			i--
			continue
		}

		if strings.HasPrefix(trimmed, "|") && i+1 < len(raw) && tableSepRe.MatchString(strings.TrimSpace(raw[i+1])) {
			flush()
			header := splitRow(trimmed)
			sep := splitRow(strings.TrimSpace(raw[i+1]))
			align := make([]string, len(header))
			for j := 0; j < len(header) && j < len(sep); j++ {
				c := sep[j]
				switch {
				case strings.HasPrefix(c, ":") && strings.HasSuffix(c, ":"):
					align[j] = "center"
				case strings.HasSuffix(c, ":"):
					align[j] = "right"
				default:
					align[j] = "left"
				}
			}
			i += 2
			var rows [][]string
			for i < len(raw) && strings.HasPrefix(strings.TrimSpace(raw[i]), "|") {
				rows = append(rows, splitRow(raw[i]))
				i++
			}
			blocks = append(blocks, block{kind: "table", rows: append([][]string{header}, rows...), align: align})
			i--
			continue
		}

		if listItemRe.MatchString(trimmed) {
			flush()
			var items []string
			for i < len(raw) {
				t := raw[i]
				if strings.TrimSpace(t) == "" || !listItemRe.MatchString(t) {
					break
				}
				items = append(items, t)
				i++
			}
			blocks = append(blocks, block{kind: "list", lines: items})
			i--
			continue
		}

		para = append(para, line)
	}

	if inCode {
		blocks = append(blocks, block{kind: "code", lines: code, lang: codeLang})
	}
	flush()
	return blocks
}

func renderBlock(b *strings.Builder, blk block) {
	switch blk.kind {
	case "hr":
		b.WriteString("<hr>")
	case "code":
		lang := ""
		if blk.lang != "" && langRe.MatchString(blk.lang) {
			lang = " class=\"language-" + blk.lang + "\""
		}
		b.WriteString("<pre><code" + lang + ">")
		b.WriteString(html.EscapeString(strings.Join(blk.lines, "\n")))
		b.WriteString("</code></pre>")
	case "quote":
		b.WriteString("<blockquote>")
		for _, sub := range parseBlocks(strings.Join(blk.lines, "\n")) {
			renderBlock(b, sub)
		}
		b.WriteString("</blockquote>")
	case "table":
		renderTable(b, blk)
	case "list":
		renderList(b, blk.lines)
	case "para":
		b.WriteString("<p>")
		b.WriteString(inline(strings.Join(blk.lines, " ")))
		b.WriteString("</p>")
	default: // h1..h6
		text := blk.lines[0]
		fmt.Fprintf(b, "<h%c id=\"%s\">%s</h%c>", blk.kind[1], slug(text), inline(text), blk.kind[1])
	}
}

// item is one list entry with its nested children.
type item struct {
	indent int
	text   string
	ord    bool
	kids   []*item
}

func renderList(b *strings.Builder, lines []string) {
	var root []*item
	var stack []*item
	for _, ln := range lines {
		m := listItemRe.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		indent := len(m[1])
		it := &item{indent: indent, text: m[3], ord: m[2][0] >= '0' && m[2][0] <= '9'}
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			root = append(root, it)
		} else {
			stack[len(stack)-1].kids = append(stack[len(stack)-1].kids, it)
		}
		stack = append(stack, it)
	}
	renderItems(b, root)
}

func renderItems(b *strings.Builder, items []*item) {
	if len(items) == 0 {
		return
	}
	if items[0].ord {
		b.WriteString("<ol>")
	} else {
		b.WriteString("<ul>")
	}
	for _, it := range items {
		b.WriteString("<li>")
		b.WriteString(inline(it.text))
		if len(it.kids) > 0 {
			renderItems(b, it.kids)
		}
		b.WriteString("</li>")
	}
	if items[0].ord {
		b.WriteString("</ol>")
	} else {
		b.WriteString("</ul>")
	}
}

func renderTable(b *strings.Builder, blk block) {
	rows := blk.rows
	cols := len(blk.align)
	b.WriteString("<div class=\"tbl\"><table><thead><tr>")
	for j := 0; j < cols; j++ {
		b.WriteString("<th" + alignAttr(blk.align, j) + ">")
		b.WriteString(inline(rows[0][j]))
		b.WriteString("</th>")
	}
	b.WriteString("</tr></thead><tbody>")
	for _, row := range rows[1:] {
		b.WriteString("<tr>")
		for j := 0; j < cols; j++ {
			cell := ""
			if j < len(row) {
				cell = row[j]
			}
			b.WriteString("<td" + alignAttr(blk.align, j) + ">")
			b.WriteString(inline(cell))
			b.WriteString("</td>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</tbody></table></div>")
}

func alignAttr(align []string, j int) string {
	if j < len(align) {
		switch align[j] {
		case "center":
			return " style=\"text-align:center\""
		case "right":
			return " style=\"text-align:right\""
		}
	}
	return ""
}

// splitRow splits a GFM pipe-table row into cells.
func splitRow(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

// inline escapes HTML then applies inline markdown formatting.
func inline(s string) string {
	s = html.EscapeString(s)
	return inlineRe.ReplaceAllStringFunc(s, func(m string) string {
		switch {
		case strings.HasPrefix(m, "`"):
			return "<code>" + m[1:len(m)-1] + "</code>"
		case strings.HasPrefix(m, "**"):
			return "<strong>" + m[2:len(m)-2] + "</strong>"
		case strings.HasPrefix(m, "*"):
			return "<em>" + m[1:len(m)-1] + "</em>"
		case strings.HasPrefix(m, "~~"):
			return "<del>" + m[2:len(m)-2] + "</del>"
		default: // [text](url)
			inner := m[1:]
			idx := strings.Index(inner, "](")
			text, href := inner[:idx], inner[idx+2:len(inner)-1]
			if !safeURL(href) {
				// href sudah di-escape di atas (html.EscapeString), jangan
				// dirender sebagai anchor bila scheme tidak dikenal
				return text
			}
			return "<a href=\"" + href + "\">" + text + "</a>"
		}
	})
}

// safeURL hanya mengizinkan protokol aman atau link relatif; `javascript:` dll
// dirender sebagai teks biasa.
func safeURL(u string) bool {
	lower := strings.ToLower(u)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(u, "/") ||
		strings.HasPrefix(u, "#") {
		return true
	}
	// tanpa ": " berarti relatif (mis. docs/guide.md)
	return !strings.Contains(lower, ":")
}

func slug(s string) string {
	s = strings.ToLower(s)
	s = nonSlugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "section"
	}
	return s
}

// Title extracts the first H1 from a markdown source for listings.
func Title(md string) string {
	for _, ln := range strings.Split(md, "\n") {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "# ") {
			if title := strings.TrimSpace(t[2:]); title != "" {
				return stripMarkdown(title)
			}
		}
	}
	return ""
}

func stripMarkdown(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "*", "")
	s = codeRe.ReplaceAllStringFunc(s, func(m string) string { return m[1 : len(m)-1] })
	s = linkRe.ReplaceAllString(s, "$1")
	return s
}
