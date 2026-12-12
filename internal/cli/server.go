package cli

import (
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/handlers"
)

// NewHandler serves files read-only. bindHost is the address the server listens
// on. A nil accessLog disables logging.
func NewHandler(files http.FileSystem, bindHost string, accessLog io.Writer) http.Handler {
	handler := guard(http.FileServer(files), bindHost)

	if accessLog != nil {
		handler = handlers.CombinedLoggingHandler(accessLog, handler)
	}

	return dropUserInfo(handler)
}

// NewServer returns an HTTP server which does not wait forever for slow
// clients. There is no write timeout to not cut off large downloads.
func NewServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
}

func guard(next http.Handler, bindHost string) http.Handler {
	loopbackOnly := isLoopback(bindHost)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// Refuse foreign names on loopback, otherwise a website could read the
		// files via DNS rebinding.
		if loopbackOnly && !isLoopback(hostname(r.Host)) {
			http.Error(w, "Forbidden host", http.StatusForbidden)
			return
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// dropUserInfo protects the access log: gorilla/handlers writes the user name
// of an absolute request URI unescaped, which allows to forge log lines.
func dropUserInfo(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.User != nil {
			r = r.Clone(r.Context())
			r.URL.User = nil
		}

		next.ServeHTTP(w, r)
	})
}

// hostname strips the optional port from a Host header.
func hostname(hostport string) string {
	if host, _, err := net.SplitHostPort(hostport); err == nil {
		return host
	}

	return hostport
}

func isLoopback(host string) bool {
	host = strings.Trim(host, "[]")

	return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
}
