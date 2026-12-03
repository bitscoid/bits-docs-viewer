package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bits-docs-viewer/internal/docs"
)

//go:embed templates/*.html
var templateFS embed.FS

// icons is a small registry of inline SVG marks.
var icons = map[string]string{
	"logo":     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/></svg>`,
	"home":     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M9 22V12h6v10"/></svg>`,
	"folder":   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2z"/></svg>`,
	"file":     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M9 13h6M9 17h6"/></svg>`,
	"search":   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/></svg>`,
	"chev":     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`,
	"copy":     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>`,
	"raw":      `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3H7a2 2 0 0 0-2 2v5a2 2 0 0 1-2 2 2 2 0 0 1 2 2v5a2 2 0 0 0 2 2h1"/><path d="M16 21h1a2 2 0 0 0 2-2v-5a2 2 0 0 1 2-2 2 2 0 0 1-2-2V5a2 2 0 0 0-2-2h-1"/></svg>`,
	"down":     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="M7 10l5 5 5-5"/><path d="M12 15V3"/></svg>`,
	"disk":     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="3"/><path d="M12 6v1M12 17v1M6 12h1M17 12h1"/></svg>`,
	"clock":    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/></svg>`,
	"calendar": `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M16 2v4M8 2v4M3 10h18"/></svg>`,
	"arrow":    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M12 5l7 7-7 7"/></svg>`,
	"layers":   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83z"/><path d="m22 17.65-9.17 4.16a2 2 0 0 1-1.66 0L2 17.65"/><path d="m22 12.65-9.17 4.16a2 2 0 0 1-1.66 0L2 12.65"/></svg>`,
}

// views carry data into templates.

// pgItem is one pager link on a paginated list.
type pgItem struct {
	Text    string
	Href    string
	Current bool
}

// paginate slices a list to one page and builds pager links. base is the list
// URL (without query); extra is appended to every link (e.g. "&q=..."). It
// returns the pager plus the lo/hi slice bounds (0,0 when empty).
func paginate(total, page, per int, base, extra string) ([]pgItem, int, int) {
	if total == 0 {
		return nil, 0, 0
	}
	pages := (total + per - 1) / per
	if page > pages {
		page = pages
	}
	lo, hi := (page-1)*per, page*per
	if hi > total {
		hi = total
	}
	items := make([]pgItem, 0, pages)
	for p := 1; p <= pages; p++ {
		items = append(items, pgItem{
			Text:    strconv.Itoa(p),
			Href:    base + "?page=" + strconv.Itoa(p) + extra,
			Current: p == page,
		})
	}
	return items, lo, hi
}

type homeView struct {
	Index   *docs.Index
	Folders []folderPreview
	Stats   homeStats
	Pages   []pgItem
}

type homeStats struct {
	TotalDocs, TotalFolders int
	TotalSizeB              int64
	LastFolder              string
	LastDate                time.Time
	Split                   []splitSeg
}

type splitSeg struct {
	Label string
	Count int
	Pct   int
	Hue   int
	Mute  bool // segmen gabungan "Lainnya" (folder di luar top-N)
}

type folderPreview struct {
	Name, Slug string
	Count      int
	Latest     time.Time
	Docs       []*docs.Doc
}

type folderView struct {
	Folder *docs.Folder
	Docs   []*docs.Doc
	Query  string
	Pages  []pgItem
	Base   string
}

type docView struct {
	Folder   *docs.Folder
	Doc      *docs.Doc
	HTML     template.HTML
	Headings []docs.Heading
}

var idMonths = []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

var templates = template.Must(template.New("pages").Funcs(template.FuncMap{
	"svg": func(name string) template.HTML {
		// width/height="1em" = fallback aman: jika CSS selector terlewat,
		// ikon tak pernah meledak ke 300px default SVG. CSS override menang.
		s := strings.Replace(icons[name], "<svg ", `<svg width="1em" height="1em" `, 1)
		return template.HTML(s)
	},
	"year": func() int { return time.Now().Year() },
	"size": func(n int64) string {
		switch {
		case n >= 1<<20:
			return strconv.FormatFloat(float64(n)/(1<<20), 'f', 1, 64) + " MB"
		case n >= 1<<10:
			return strconv.FormatFloat(float64(n)/(1<<10), 'f', 0, 64) + " KB"
		default:
			return strconv.FormatInt(n, 10) + " B"
		}
	},
	"idate": func(t time.Time) string {
		return fmt.Sprintf("%02d %s %d", t.Day(), idMonths[int(t.Month())-1], t.Year())
	},
	"itime":  func(t time.Time) string { return t.Format("15:04") },
	"nudate": func(t time.Time) string { return t.Format("02-01-2006") },
}).ParseFS(templateFS, "templates/*.html"))

// renderPage renders into memory first so a template error still produces a
// clean 500 instead of a half-written page.
func renderPage(w http.ResponseWriter, name string, data any, logger *slog.Logger) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		logger.Error("render template", "template", name, "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Write(buf.Bytes())
}
