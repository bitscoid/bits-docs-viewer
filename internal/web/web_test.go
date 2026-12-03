package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"bits-docs-viewer/internal/config"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// testServer returns a Server rooted at a temp DOCS_DIR containing one folder
// "F" with a.md, ready for handler tests.
func testServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "F"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := New(config.Config{DocsDir: dir, CacheTTL: time.Hour}, discardLogger())
	return srv, dir
}

func TestPaginate(t *testing.T) {
	// kosong
	if items, lo, hi := paginate(0, 1, 4, "/", ""); items != nil || lo != 0 || hi != 0 {
		t.Errorf("paginate(0) = %v,%d,%d; want nil,0,0", items, lo, hi)
	}
	// halaman normal
	items, lo, hi := paginate(13, 1, 4, "/", "")
	if lo != 0 || hi != 4 || len(items) != 4 {
		t.Errorf("paginate(13,1) = lo=%d hi=%d pages=%d; want 0,4,4", lo, hi, len(items))
	}
	if !items[0].Current || items[1].Current {
		t.Errorf("halaman 1 harus current, bukan halaman 2")
	}
	// page di luar jangkauan → di-clamp
	items, lo, hi = paginate(13, 99, 4, "/", "")
	if lo != 12 || hi != 13 || len(items) != 4 || !items[3].Current {
		t.Errorf("paginate(13,99) = lo=%d hi=%d pages=%d cur(3)=%v; want 12,13,4,true", lo, hi, len(items), items[3].Current)
	}
	// tepat habis
	_, lo, hi = paginate(8, 2, 4, "/", "")
	if lo != 4 || hi != 8 {
		t.Errorf("paginate(8,2) = %d,%d; want 4,8", lo, hi)
	}
}

func TestParsePage(t *testing.T) {
	cases := []struct{ q, want string }{
		{"", "1"}, {"3", "3"}, {"0", "1"}, {"-2", "1"}, {"abc", "1"}, {"999", "999"},
	}
	for _, c := range cases {
		req := httptest.NewRequest("GET", "/?page="+c.q, nil)
		got, want := parsePage(req), mustAtoi(t, c.want)
		if got != want {
			t.Errorf("parsePage(?page=%q) = %d, want %d", c.q, got, want)
		}
	}
}

func TestHandleRawContentDisposition(t *testing.T) {
	srv, dir := testServer(t)
	// judul mengandung karakter yang bisa merusak header (quote + newline)
	content := []byte("# Judul \"aneh\"\nbaris \u00e9ks\n")
	if err := os.WriteFile(filepath.Join(dir, "F", "a.md"), content, 0o644); err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/raw/F/a", nil)
	req.SetPathValue("folder", "F")
	req.SetPathValue("doc", "a")
	srv.handleRaw(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	cd := w.Header().Get("Content-Disposition")
	if !strings.Contains(cd, "inline") {
		t.Errorf("Content-Disposition tanpa inline: %q", cd)
	}
	if strings.Contains(cd, "\r") || strings.Contains(cd, "\n") {
		t.Errorf("Content-Disposition mengandung newline (injection): %q", cd)
	}
	if got := w.Body.String(); got != string(content) {
		t.Errorf("body tak sama: got %q want %q", got, content)
	}
}

func TestGzipHTMLAndVary(t *testing.T) {
	srv, dir := testServer(t)
	if err := os.WriteFile(filepath.Join(dir, "F", "a.md"), []byte("# A\n\ntext"), 0o644); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("status = %d", w.Code)
	}
	if got := w.Header().Get("Content-Encoding"); got != "gzip" {
		t.Errorf("Content-Encoding = %q, want gzip", got)
	}
	if w.Header().Get("Vary") == "" {
		t.Errorf("Vary tidak di-set untuk respons gzip")
	}

	// non-HTML tidak boleh digzip
	req2 := httptest.NewRequest("GET", "/healthz", nil)
	req2.Header.Set("Accept-Encoding", "gzip")
	w2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w2, req2)
	if w2.Header().Get("Content-Encoding") == "gzip" {
		t.Errorf("healthz (JSON) tidak boleh gzip")
	}
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("atoi(%q): %v", s, err)
	}
	return n
}
