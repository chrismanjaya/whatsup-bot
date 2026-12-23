package web

import (
	"compress/gzip"
	"net/http"
	"strings"
	"sync"
)

// gzipWriters are reused: each holds a large buffer, and the server is small.
var gzipWriters = sync.Pool{
	New: func() any { return gzip.NewWriter(nil) },
}

type compressedWriter struct {
	http.ResponseWriter
	gzip *gzip.Writer
}

func (w *compressedWriter) WriteHeader(status int) {
	w.Header().Del("Content-Length")
	w.ResponseWriter.WriteHeader(status)
}

func (w *compressedWriter) Write(data []byte) (int, error) {
	return w.gzip.Write(data)
}

// compress shrinks text responses to about a fifth. The server's monthly traffic is limited.
func compress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Encoding")
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		// a part of a compressed file would be unreadable
		r.Header.Del("Range")
		w.Header().Set("Content-Encoding", "gzip")

		writer := gzipWriters.Get().(*gzip.Writer)
		writer.Reset(w)
		next.ServeHTTP(&compressedWriter{ResponseWriter: w, gzip: writer}, r)
		_ = writer.Close() // fails only when the visitor is gone
		gzipWriters.Put(writer)
	})
}
