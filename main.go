package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

var (
	addr string
	dir  string
)

func init() {
	flag.StringVar(&addr, "addr", ":8001", "http server port")
	flag.StringVar(&dir, "dir", "./", "resource directory path")
	flag.Parse()
}

func main() {
	server := http.Server{
		Addr:              addr,
		ReadHeaderTimeout: time.Minute,
		IdleTimeout:       time.Minute,
	}
	fileServer := http.FileServer(http.Dir(dir))
	handlerFn := func(w http.ResponseWriter, r *http.Request) {
		dumpRequest(r)
		r.Header.Del("If-Modified-Since") // prevent incorrect cache
		fileServer.ServeHTTP(w, r)
	}
	serveMux := http.NewServeMux()
	serveMux.HandleFunc("/", handlerFn)
	server.Handler = serveMux
	err := server.ListenAndServe()
	if err != nil {
		log.Fatalln(err)
	}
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
