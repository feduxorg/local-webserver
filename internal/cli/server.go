package cli

import (
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/handlers"
)

// NewHandler serves files read-only. bindName is the interface the user asked
// for, listenIP the address it resolved to. A nil accessLog disables logging.
func NewHandler(files http.FileSystem, bindName string, listenIP net.IP, accessLog io.Writer) http.Handler {
	handler := guard(http.FileServer(files), bindName, listenIP)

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
		// Let "OPTIONS *" pass the same checks and log as everything else.
		DisableGeneralOptionsHandler: true,
	}
}

func guard(next http.Handler, bindName string, listenIP net.IP) http.Handler {
	loopbackOnly := listenIP.IsLoopback()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// Refuse foreign names on loopback, otherwise a website could read the
		// files via DNS rebinding.
		if loopbackOnly && !isLocalName(hostname(r.Host), bindName) {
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

// isLocalName reports whether a website cannot choose this name: localhost, a
// loopback address or the name the user started the server with.
func isLocalName(host, bindName string) bool {
	host = strings.Trim(host, "[]")

	return strings.EqualFold(host, "localhost") || strings.EqualFold(host, bindName) || net.ParseIP(host).IsLoopback()
}
