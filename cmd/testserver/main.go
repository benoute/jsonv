package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// --- Main ---

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	dir := flag.String("dir", "testdata", "directory of JSON fixtures")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		entries, err := os.ReadDir(*dir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintln(w, "<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>jsonv test fixtures</title></head><body><h1>jsonv test fixtures</h1><ul>")
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			fmt.Fprintf(w, "<li><a href=\"/json/%s\">%s</a> (application/json) | <a href=\"/strict/%s\">strict CSP</a> | <a href=\"/ld/%s\">application/ld+json</a> | <a href=\"/ndjson/%s\">application/x-ndjson</a></li>\n", name, name, name, name, name)
		}
		fmt.Fprintln(w, "</ul></body></html>")
	})

	serveFixture := func(contentType string, strictCSP bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			name := filepath.Base(r.PathValue("file"))
			if strings.Contains(name, "..") {
				http.Error(w, "invalid path", http.StatusBadRequest)
				return
			}
			data, err := os.ReadFile(filepath.Join(*dir, name))
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", contentType)
			if strictCSP {
				w.Header().Set("Content-Security-Policy", "default-src 'none'")
			}
			_, _ = w.Write(data)
		}
	}

	mux.HandleFunc("GET /json/{file}", serveFixture("application/json; charset=utf-8", false))
	mux.HandleFunc("GET /strict/{file}", serveFixture("application/json; charset=utf-8", true))
	mux.HandleFunc("GET /ld/{file}", serveFixture("application/ld+json; charset=utf-8", false))
	mux.HandleFunc("GET /ndjson/{file}", serveFixture("application/x-ndjson; charset=utf-8", false))

	log.Printf("Serving jsonv fixtures at http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
