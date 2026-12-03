package docs

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Doc describes one markdown file.
type Doc struct {
	Folder string
	Title  string
	Slug   string // URL slug: relative path without .md, '/' -> '-'
	Path   string
	Size   int64
	Mod    time.Time
}

// Folder describes one browsable collection (a directory under the root).
type Folder struct {
	Name   string
	Slug   string
	Docs   []*Doc
	Count  int
	Latest time.Time
}

// Index is an immutable snapshot of the document tree.
type Index struct {
	Folders []*Folder
	BySlug  map[string]*Folder
	Total   int
}

// NewIndex walks the root and builds a snapshot of all markdown documents.
func NewIndex(root string) (*Index, error) {
	idx := &Index{BySlug: map[string]*Folder{}}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		dir := filepath.Join(root, e.Name())
		f := &Folder{Name: e.Name(), Slug: e.Name()}
		filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if d.Name() != e.Name() && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			name := d.Name()
			if !strings.HasSuffix(strings.ToLower(name), ".md") || strings.HasPrefix(name, ".") {
				return nil
			}
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return nil
			}
			slug := strings.TrimSuffix(rel, ".md")
			slug = strings.ReplaceAll(slug, string(os.PathSeparator), "-") // ponytail: flattens nested docs; upgrade to /-separated routing if nested trees grow
			var size int64
			var mod time.Time
			if info, err := d.Info(); err == nil {
				size, mod = info.Size(), info.ModTime()
			}
			doc := &Doc{
				Folder: e.Name(),
				Title:  titleFromFile(path, name),
				Slug:   slug,
				Path:   path,
				Size:   size,
				Mod:    mod,
			}
			f.Docs = append(f.Docs, doc)
			if mod.After(f.Latest) {
				f.Latest = mod
			}
			return nil
		})
		if len(f.Docs) == 0 {
			continue
		}
		sort.Slice(f.Docs, func(i, j int) bool { return f.Docs[i].Title < f.Docs[j].Title })
		f.Count = len(f.Docs)
		idx.Folders = append(idx.Folders, f)
		idx.BySlug[f.Slug] = f
		idx.Total += f.Count
	}
	sort.Slice(idx.Folders, func(i, j int) bool { return idx.Folders[i].Name < idx.Folders[j].Name })
	return idx, nil
}

func titleFromFile(path, fallback string) string {
	f, err := os.Open(path)
	if err != nil {
		return prettify(strings.TrimSuffix(fallback, ".md"))
	}
	defer f.Close()
	buf := make([]byte, 2048)
	n, _ := f.Read(buf)
	if t := Title(string(buf[:n])); t != "" {
		return t
	}
	return prettify(strings.TrimSuffix(fallback, ".md"))
}

func prettify(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	return strings.TrimSpace(s)
}

// Cache holds an immutable index snapshot, rebuilt at most every TTL.
type Cache struct {
	ttl   time.Duration
	root  string
	mu    sync.Mutex
	idx   *Index
	built time.Time
}

// NewCache returns a cache rooted at dir.
func NewCache(ttl time.Duration, root string) *Cache {
	return &Cache{ttl: ttl, root: root}
}

// Index returns the current snapshot, rebuilding it when stale or missing.
// Rebuild happens OUTSIDE the lock whenever a previous snapshot exists, so a
// slow walk never stalls /healthz or unrelated requests — they serve the
// previous snapshot meanwhile.
func (c *Cache) Index() *Index {
	c.mu.Lock()
	if c.idx != nil && time.Since(c.built) < c.ttl {
		idx := c.idx
		c.mu.Unlock()
		return idx
	}
	if c.idx != nil {
		// stale: swap-in a fresh snapshot, serve the old one if rebuild fails
		c.mu.Unlock()
		if idx, err := NewIndex(c.root); err == nil && idx != nil {
			c.mu.Lock()
			// lewati jika goroutine lain baru saja rebuild (< 2 detik)
			if time.Since(c.built) >= 2*time.Second {
				c.idx, c.built = idx, time.Now()
			}
			c.mu.Unlock()
		}
		c.mu.Lock()
		idx := c.idx
		c.mu.Unlock()
		return idx
	}
	// first build blocks; leaves an empty index if the root is unreadable
	c.mu.Unlock()
	idx, err := NewIndex(c.root)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil && idx != nil {
		c.idx, c.built = idx, time.Now()
	} else {
		c.idx, c.built = &Index{BySlug: map[string]*Folder{}}, time.Now()
	}
	return c.idx
}

// Doc resolves a document by folder slug and doc slug.
func (c *Cache) Doc(folderSlug, docSlug string) *Doc {
	idx := c.Index()
	f := idx.BySlug[folderSlug]
	if f == nil {
		return nil
	}
	for _, d := range f.Docs {
		if d.Slug == docSlug {
			return d
		}
	}
	return nil
}

// Content reads a document's raw markdown bytes.
func (d *Doc) Content() ([]byte, error) {
	return os.ReadFile(d.Path)
}
