package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/For-ACGN/Go-HFS"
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
	handler, err := hfs.NewHandler("/", dir)
	if err != nil {
		log.Fatalln(err)
	}
	server := http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: time.Minute,
		IdleTimeout:       time.Minute,
	}
	err = server.ListenAndServe()
	if err != nil {
		log.Fatalln(err)
	}
}
