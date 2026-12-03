package web

import (
	"compress/gzip"
	"io"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

const contentSecurityPolicy = "default-src 'none'; img-src 'self' data:; " +
	"media-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; " +
	"connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				s.logger.Error("panic recovered",
					"path", r.URL.Path,
					"panic", recovered,
					"stack", string(debug.Stack()),
				)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Content-Security-Policy", contentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

// logRequests records one structured line per request and transparently
// gzips HTML.
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, req: r}
		defer func() {
			if rw.gz != nil {
				rw.gz.Close()
			}
		}()

		next.ServeHTTP(rw, r)

		status := rw.status
		if status == 0 {
			status = http.StatusOK
		}
		s.logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"bytes", rw.written,
			"dur", time.Since(start).Round(time.Microsecond),
			"remote", r.RemoteAddr,
		)
	})
}

type responseWriter struct {
	http.ResponseWriter
	req     *http.Request
	status  int
	written int64
	gz      *gzip.Writer
}

func (rw *responseWriter) WriteHeader(code int) {
	if rw.status != 0 {
		return
	}
	rw.status = code
	if code == http.StatusOK || code == http.StatusNotModified {
		rw.maybeGzip()
	}
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(p []byte) (int, error) {
	if rw.status == 0 {
		rw.WriteHeader(http.StatusOK)
	}
	if rw.gz != nil {
		n, err := rw.gz.Write(p)
		rw.written += int64(n)
		return n, err
	}
	n, err := rw.ResponseWriter.Write(p)
	rw.written += int64(n)
	return n, err
}

func (rw *responseWriter) maybeGzip() {
	if !strings.Contains(rw.Header().Get("Content-Type"), "text/html") {
		return
	}
	if !strings.Contains(rw.req.Header.Get("Accept-Encoding"), "gzip") {
		return
	}
	rw.Header().Del("Content-Length")
	rw.Header().Set("Content-Encoding", "gzip")
	rw.Header().Add("Vary", "Accept-Encoding")
	rw.gz = gzip.NewWriter(rw.ResponseWriter)
}

func (rw *responseWriter) Flush() {
	if rw.gz != nil {
		rw.gz.Flush()
	}
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (rw *responseWriter) ReadFrom(r io.Reader) (int64, error) {
	if rw.gz != nil {
		return io.Copy(struct{ io.Writer }{rw}, r)
	}
	if rf, ok := rw.ResponseWriter.(io.ReaderFrom); ok {
		return rf.ReadFrom(r)
	}
	return io.Copy(rw.ResponseWriter, r)
}
