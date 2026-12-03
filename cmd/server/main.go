// Server роздає HLS-потік (/hls/) та демонстраційну сторінку (/).
package main

import (
	"flag"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

// mediaHeaders гарантовано виставляє MIME-типи та кешування за розширенням.
func mediaHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		switch strings.ToLower(filepath.Ext(r.URL.Path)) {
		case ".m3u8":
			h.Set("Content-Type", "application/vnd.apple.mpegurl")
			h.Set("Cache-Control", "no-cache")
		case ".ts":
			h.Set("Content-Type", "video/MP2T")
			h.Set("Cache-Control", "max-age=3600")
		case ".m4s":
			h.Set("Content-Type", "video/iso.segment")
			h.Set("Cache-Control", "max-age=3600")
		}
		if r.Method == http.MethodOptions {
			h.Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if sw.status == 0 {
			sw.status = http.StatusOK
		}
		log.Printf("[HTTP] %s %s %d %s Content-Type: %s [Bytes: %s]",
			r.Method, r.URL.Path, sw.status, http.StatusText(sw.status),
			sw.Header().Get("Content-Type"), strconv.Itoa(sw.bytes))
	})
}

func main() {
	addr := flag.String("addr", ":8080", "адреса прослуховування")
	hlsDir := flag.String("hls", "hls", "каталог з HLS-файлами")
	staticDir := flag.String("static", "static", "каталог зі статичними файлами")
	flag.Parse()

	mux := http.NewServeMux()
	mux.Handle("/hls/", mediaHeaders(http.StripPrefix("/hls/", http.FileServer(http.Dir(*hlsDir)))))
	mux.Handle("/", http.FileServer(http.Dir(*staticDir)))

	log.Printf("[SERVER] Media streaming server started on http://localhost%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, logging(mux)))
}
