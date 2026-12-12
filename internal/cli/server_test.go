package cli

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// listenIP mimics what net.Listen resolves the interface name to.
func listenIP(bindHost string) net.IP {
	switch bindHost {
	case "localhost", "localhost.":
		return net.ParseIP("127.0.0.1")
	case "ip6-localhost":
		return net.ParseIP("::1")
	}

	return net.ParseIP(bindHost)
}

func testHandler(t *testing.T, bindHost string, accessLog io.Writer) http.Handler {
	t.Helper()

	return NewHandler(newSafeFiles(t, newFixture(t)), bindHost, listenIP(bindHost), accessLog)
}

func serve(handler http.Handler, method, host string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/public.txt", nil)
	request.Host = host
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	return recorder
}

// A website can point its own DNS name at 127.0.0.1 (DNS rebinding) and read
// the served files from the visitor's browser.
func TestHandlerChecksHostOnLoopback(t *testing.T) {
	cases := []struct {
		bind, host string
		want       int
	}{
		{"127.0.0.1", "127.0.0.1:8080", http.StatusOK},
		{"127.0.0.1", "localhost:8080", http.StatusOK},
		{"127.0.0.1", "LocalHost", http.StatusOK},
		{"::1", "[::1]:8080", http.StatusOK},
		{"::1", "[::1]", http.StatusOK},
		{"127.0.0.2", "127.0.0.2:8080", http.StatusOK},
		{"127.0.0.1", "evil.example:8080", http.StatusForbidden},
		{"127.0.0.1", "127.0.0.1.evil.example", http.StatusForbidden},
		{"127.0.0.1", "192.168.1.10:8080", http.StatusForbidden},
		{"localhost", "evil.example", http.StatusForbidden},
		{"::1", "evil.example", http.StatusForbidden},
		{"ip6-localhost", "evil.example", http.StatusForbidden},
		{"ip6-localhost", "ip6-localhost:8080", http.StatusOK},
		{"localhost.", "evil.example", http.StatusForbidden},
		{"0.0.0.0", "myhost.local:8080", http.StatusOK},
		{"192.168.1.10", "myhost.local:8080", http.StatusOK},
	}

	for _, c := range cases {
		if got := serve(testHandler(t, c.bind, nil), http.MethodGet, c.host).Code; got != c.want {
			t.Errorf("bind %s, Host %q: status %d, want %d", c.bind, c.host, got, c.want)
		}
	}
}

func TestHandlerOnlyAllowsReading(t *testing.T) {
	handler := testHandler(t, "127.0.0.1", nil)

	for method, want := range map[string]int{
		http.MethodGet:    http.StatusOK,
		http.MethodHead:   http.StatusOK,
		http.MethodPost:   http.StatusMethodNotAllowed,
		http.MethodPut:    http.StatusMethodNotAllowed,
		http.MethodDelete: http.StatusMethodNotAllowed,
		http.MethodTrace:  http.StatusMethodNotAllowed,
	} {
		response := serve(handler, method, "localhost")
		if response.Code != want {
			t.Errorf("%s: status %d, want %d", method, response.Code, want)
		}
		if want == http.StatusMethodNotAllowed && response.Header().Get("Allow") != "GET, HEAD" {
			t.Errorf("%s: Allow header %q", method, response.Header().Get("Allow"))
		}
	}
}

func TestHandlerDisablesContentSniffing(t *testing.T) {
	response := serve(testHandler(t, "127.0.0.1", nil), http.MethodGet, "localhost")

	if got := response.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options %q, want nosniff", got)
	}
}

func TestHandlerLogCannotBeForged(t *testing.T) {
	var accessLog bytes.Buffer
	handler := testHandler(t, "127.0.0.1", &accessLog)

	request := httptest.NewRequest(http.MethodGet, "http://a%0AFORGED@localhost/public.txt", nil)
	handler.ServeHTTP(httptest.NewRecorder(), request)

	if lines := strings.Count(accessLog.String(), "\n"); lines != 1 {
		t.Errorf("one request produced %d log lines:\n%s", lines, accessLog.String())
	}
}

func TestHandlerLogsRefusedRequests(t *testing.T) {
	var accessLog bytes.Buffer

	serve(testHandler(t, "127.0.0.1", &accessLog), http.MethodGet, "evil.example")

	if !strings.Contains(accessLog.String(), " 403 ") {
		t.Errorf("refused request is not logged: %q", accessLog.String())
	}
}

func TestServerLimitsSlowClients(t *testing.T) {
	server := NewServer(http.NotFoundHandler())

	if server.ReadHeaderTimeout <= 0 || server.ReadTimeout <= 0 || server.IdleTimeout <= 0 || server.MaxHeaderBytes <= 0 {
		t.Errorf("server has unlimited settings: %+v", server)
	}
	// A write timeout would cut off large downloads.
	if server.WriteTimeout != 0 {
		t.Errorf("WriteTimeout %s, want none", server.WriteTimeout)
	}
}

// Otherwise net/http answers "OPTIONS *" itself, without check and log.
func TestServerLeavesOptionsToHandler(t *testing.T) {
	if !NewServer(http.NotFoundHandler()).DisableGeneralOptionsHandler {
		t.Error("general OPTIONS handler is enabled")
	}
}
