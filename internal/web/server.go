// Package web wires the HTTP routes, middleware and templates.
package web

import (
	"html/template"
	"io"
	"log/slog"
	"math"
	"mime"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"bits-docs-viewer/internal/config"
	"bits-docs-viewer/internal/docs"
)

// Server carries the cache, logger and start time.
type Server struct {
	cfg     config.Config
	cache   *docs.Cache
	logger  *slog.Logger
	started time.Time
}

// New returns a Server ready to serve.
func New(cfg config.Config, logger *slog.Logger) *Server {
	return &Server{
		cfg:     cfg,
		cache:   docs.NewCache(cfg.CacheTTL, cfg.DocsDir),
		logger:  logger,
		started: time.Now(),
	}
}

// Warm builds the index once at startup so the first request is cheap.
func (s *Server) Warm() {
	idx := s.cache.Index()
	s.logger.Info("index warm",
		"folders", len(idx.Folders),
		"documents", idx.Total,
		"docs_dir", s.cfg.DocsDir,
	)
}

// Handler returns the full middleware-wrapped HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleHome)
	mux.HandleFunc("GET /f/{folder}", s.handleFolder)
	mux.HandleFunc("GET /f/{folder}/{doc}", s.handleDoc)
	mux.HandleFunc("GET /raw/{folder}/{doc}", s.handleRaw)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	return s.recoverPanic(s.securityHeaders(s.logRequests(mux)))
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	idx := s.cache.Index()
	page := parsePage(r)
	const perPage = 4
	view := homeView{Index: idx, Stats: buildHomeStats(idx)}
	for _, f := range idx.Folders {
		preview := folderPreview{Name: f.Name, Slug: f.Slug, Count: f.Count, Latest: f.Latest}
		if len(f.Docs) > 3 {
			preview.Docs = f.Docs[:3]
		} else {
			preview.Docs = f.Docs
		}
		view.Folders = append(view.Folders, preview)
	}
	var lo, hi int
	view.Pages, lo, hi = paginate(len(view.Folders), page, perPage, "/", "")
	view.Folders = view.Folders[lo:hi]
	renderPage(w, "home", view, s.logger)
}

// buildHomeStats aggregates the index into dashboard figures. The split bar
// shows the top maxSegs folders by document count; the rest collapse into a
// single gray "Lainnya" segment so the hero never fills up.
func buildHomeStats(idx *docs.Index) homeStats {
	const maxSegs = 3
	var st homeStats
	st.TotalDocs, st.TotalFolders = idx.Total, len(idx.Folders)

	type folderAgg struct {
		f    *docs.Folder
		size int64
	}
	var all []*docs.Doc
	var aggs []folderAgg
	for _, f := range idx.Folders {
		var size int64
		all = append(all, f.Docs...)
		for _, d := range f.Docs {
			size += d.Size
		}
		st.TotalSizeB += size
		aggs = append(aggs, folderAgg{f: f, size: size})
	}
	sort.Slice(aggs, func(i, j int) bool { return aggs[i].f.Count > aggs[j].f.Count })

	rest := 0
	for i, a := range aggs {
		if i < maxSegs {
			st.Split = append(st.Split, splitSeg{
				Label: a.f.Name, Count: a.f.Count,
				Pct: pctOf(a.f.Count, idx.Total), Hue: 210 + i*47,
			})
		} else {
			rest += a.f.Count
		}
	}
	if rest > 0 {
		st.Split = append(st.Split, splitSeg{Label: "Lainnya", Count: rest, Pct: pctOf(rest, idx.Total), Mute: true})
	}

	sort.Slice(all, func(i, j int) bool { return all[i].Mod.After(all[j].Mod) })
	if len(all) > 0 {
		st.LastFolder, st.LastDate = all[0].Folder, all[0].Mod
	}
	return st
}

func pctOf(n, total int) int {
	if total <= 0 {
		return 0
	}
	return int(math.Round(float64(n) * 100 / float64(total)))
}

func (s *Server) handleFolder(w http.ResponseWriter, r *http.Request) {
	idx := s.cache.Index()
	slug := r.PathValue("folder")
	f := idx.BySlug[slug]
	if f == nil {
		http.NotFound(w, r)
		return
	}
	query := r.URL.Query().Get("q")
	var docs []*docs.Doc
	for _, d := range f.Docs {
		if query == "" || containsFold(d.Title, query) || containsFold(d.Slug, query) {
			docs = append(docs, d)
		}
	}
	page := parsePage(r)
	const perPage = 4
	extra := ""
	if query != "" {
		extra = "&q=" + url.QueryEscape(query)
	}
	pages, lo, hi := paginate(len(docs), page, perPage, "/f/"+slug, extra)
	renderPage(w, "folder", folderView{
		Folder: f, Docs: docs[lo:hi], Query: query, Pages: pages,
		Base: "/f/" + slug,
	}, s.logger)
}

// parsePage reads the ?page= query, clamped to >= 1.
func parsePage(r *http.Request) int {
	const fallback = 1
	raw := r.URL.Query().Get("page")
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return fallback
	}
	return n
}

// folderDoc resolves a document and its folder from one immutable snapshot,
// so a cache rebuild in between can never leave the folder half-matched.
func (s *Server) folderDoc(folderSlug, docSlug string) (*docs.Folder, *docs.Doc) {
	idx := s.cache.Index()
	f := idx.BySlug[folderSlug]
	if f == nil {
		return nil, nil
	}
	for _, d := range f.Docs {
		if d.Slug == docSlug {
			return f, d
		}
	}
	return nil, nil
}

func (s *Server) handleDoc(w http.ResponseWriter, r *http.Request) {
	folder, doc := s.folderDoc(r.PathValue("folder"), r.PathValue("doc"))
	if doc == nil {
		http.NotFound(w, r)
		return
	}
	content, err := doc.Content()
	if err != nil {
		s.logger.Error("baca dokumen", "path", doc.Path, "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	markdown := string(content)
	renderPage(w, "doc", docView{
		Folder: folder, Doc: doc,
		HTML:     template.HTML(docs.Render(markdown)),
		Headings: docs.Headings(markdown),
	}, s.logger)
}

func (s *Server) handleRaw(w http.ResponseWriter, r *http.Request) {
	_, doc := s.folderDoc(r.PathValue("folder"), r.PathValue("doc"))
	if doc == nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(doc.Path)
	if err != nil {
		s.logger.Error("baca dokumen", "path", doc.Path, "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline",
		map[string]string{"filename": doc.Title + ".md"}))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Last-Modified", doc.Mod.UTC().Format(http.TimeFormat))
	// batas baca 10 MB: dokumen markdown tak wajar lebih besar
	io.Copy(w, io.LimitReader(f, 10<<20))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	idx := s.cache.Index()
	w.Header().Set("Content-Type", "application/json")
	if idx.Total == 0 {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"status":"degraded","folders":0}`))
		return
	}
	w.Write([]byte(`{"status":"ok","folders":` + strconv.Itoa(len(idx.Folders)) +
		`,"documents":` + strconv.Itoa(idx.Total) + `}`))
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}
