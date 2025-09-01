package hfs

import (
	"bytes"
	"embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// just for prevent [import _ "embed"] :)
var _ embed.FS

//go:embed web/index.html
var index []byte

type handler struct {
	dir string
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
}

func (h *handler) view(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)
	query := r.URL.Query()
	path := query.Get("path")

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
}

func (h *handler) download(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)
	query := r.URL.Query()
	path := query.Get("path")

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
}

func (h *handler) upload(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)

}

func (h *handler) rename(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)

}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	dumpRequest(r)

}

func writeError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusBadRequest)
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
