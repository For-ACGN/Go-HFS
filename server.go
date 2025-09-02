package hfs

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// just for prevent [import _ "embed"] :)
var _ embed.FS

//go:embed web/index.html
var index []byte

type handler struct {
	dir string
}

type dirEntry struct {
	IsDir   bool   `json:"is_dir"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"mod_time"`
}

// NewHandler is used to create an HTTP file system handler.
func NewHandler(pattern, dir string) (http.Handler, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if pattern == "" {
		pattern = "/"
	}
	h := &handler{dir: dir}
	mux := http.NewServeMux()
	mux.HandleFunc(pattern, h.index)
	mux.HandleFunc(pattern+"list", h.list)
	mux.HandleFunc(pattern+"view", h.view)
	mux.HandleFunc(pattern+"download", h.download)
	mux.HandleFunc(pattern+"upload", h.upload)
	mux.HandleFunc(pattern+"rename", h.rename)
	mux.HandleFunc(pattern+"delete", h.delete)
	return mux, nil
}

func (h *handler) index(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(index)
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)
	query := r.URL.Query()
	path := sanitizeDir(query.Get("path"))

	entry, err := os.ReadDir(filepath.Join(h.dir, path))
	if err != nil {
		writeError(w, err)
		return
	}
	list := make([]*dirEntry, 0, len(entry))
	for _, e := range entry {
		fi, err := e.Info()
		if err != nil {
			continue
		}
		list = append(list, &dirEntry{
			IsDir:   e.IsDir(),
			Name:    e.Name(),
			Size:    fi.Size(),
			ModTime: fi.ModTime().Unix(),
		})
	}
	err = json.NewEncoder(w).Encode(list)
	if err != nil {
		writeError(w, err)
		return
	}

	log.Println("list:", path)
}

func (h *handler) view(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)
	query := r.URL.Query()
	path := sanitizeDir(query.Get("path"))

	file, err := os.Open(filepath.Join(h.dir, path))
	if err != nil {
		writeError(w, err)
		return
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		writeError(w, err)
		return
	}
	if info.IsDir() {
		return
	}

	http.ServeContent(w, r, path, info.ModTime(), file)
	log.Println("view:", path)
}

func (h *handler) download(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)
	query := r.URL.Query()
	path := sanitizeDir(query.Get("path"))

	file, err := os.Open(filepath.Join(h.dir, path))
	if err != nil {
		writeError(w, err)
		return
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		writeError(w, err)
		return
	}
	if info.IsDir() {
		return
	}

	cd := fmt.Sprintf("attachment; filename=\"%s\"", filepath.Base(path))
	w.Header().Set("Content-Disposition", cd)
	http.ServeContent(w, r, path, info.ModTime(), file)
	log.Println("download:", path)
}

func (h *handler) upload(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)
	if r.Method != http.MethodPost {
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, err)
		return
	}
	defer func() { _ = file.Close() }()

	path := sanitizeDir(r.FormValue("path"))
	filename := filepath.Base(header.Filename)

	err = os.MkdirAll(filepath.Join(h.dir, path), 0700)
	if err != nil {
		writeError(w, err)
		return
	}
	dst, err := os.Create(filepath.Join(h.dir, path, filename))
	if err != nil {
		writeError(w, err)
		return
	}
	defer func() { _ = dst.Close() }()

	_, err = io.Copy(dst, file)
	if err != nil {
		writeError(w, err)
		return
	}
	log.Println("download:", path)
}

func (h *handler) rename(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)
	query := r.URL.Query()
	oldPath := sanitizeDir(query.Get("old"))
	newPath := sanitizeDir(query.Get("new"))

	err := os.Rename(filepath.Join(h.dir, oldPath), filepath.Join(h.dir, newPath))
	if err != nil {
		writeError(w, err)
		return
	}
	log.Println("rename:", oldPath)
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)
	query := r.URL.Query()
	path := sanitizeDir(query.Get("path"))

	err := os.Remove(filepath.Join(h.dir, path))
	if err != nil {
		writeError(w, err)
		return
	}
	log.Println("delete:", path)
}

func writeError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusBadRequest)
}

func sanitizeDir(dir string) string {
	clean := filepath.Clean(dir)
	clean = strings.TrimPrefix(clean, "..")
	clean = strings.TrimLeft(clean, "/\\")
	return clean
}

func dumpRequest(r *http.Request) {
	buf := bytes.NewBuffer(make([]byte, 0, 1024))
	_, _ = fmt.Fprintf(buf, "Remote: %s\n", r.RemoteAddr)
	_, _ = fmt.Fprintf(buf, "%s %s %s", r.Method, r.RequestURI, r.Proto)
	_, _ = fmt.Fprintf(buf, "\nHost: %s", r.Host)
	for k, v := range r.Header {
		_, _ = fmt.Fprintf(buf, "\n%s: %s", k, v[0])
	}
	log.Printf("[handle request]\n%s\n\n", buf)
}
