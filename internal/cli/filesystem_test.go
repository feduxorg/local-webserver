package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newFixture builds a served directory with a secret file next to it, outside.
func newFixture(t *testing.T) *os.Root {
	t.Helper()

	base := t.TempDir()
	served := filepath.Join(base, "served")

	files := map[string]string{
		"outside/key.txt":                    "SECRET-OUTSIDE",
		"served/public.txt":                  "public",
		"served/.env":                        "SECRET-ENV",
		"served/.git/config":                 "SECRET-GIT",
		"served/sub/.htpasswd":               "SECRET-HTPASSWD",
		"served/.well-known/security.txt":    "contact",
		"served/sub/page.txt":                "page",
		"served/.well-known/.hidden/key.txt": "SECRET-NESTED",
	}
	for name, content := range files {
		path := filepath.Join(base, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	links := map[string]string{
		"escape-dir":  "../outside",
		"escape-file": "../outside/key.txt",
		"inside":      "public.txt",
	}
	for name, target := range links {
		if err := os.Symlink(target, filepath.Join(served, name)); err != nil {
			t.Skipf("symlinks not available: %v", err)
		}
	}

	root, err := os.OpenRoot(served)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })

	return root
}

func get(t *testing.T, handler http.Handler, path string) (int, string) {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	body, err := io.ReadAll(recorder.Result().Body)
	if err != nil {
		t.Fatal(err)
	}

	return recorder.Code, string(body)
}

func TestSafeFileSystemServesAndRefuses(t *testing.T) {
	handler := http.FileServer(NewSafeFileSystem(newFixture(t)))

	for path, want := range map[string]int{
		"/public.txt":                  http.StatusOK,
		"/sub/page.txt":                http.StatusOK,
		"/inside":                      http.StatusOK,
		"/.well-known/security.txt":    http.StatusOK,
		"/.env":                        http.StatusNotFound,
		"/.git/config":                 http.StatusNotFound,
		"/.git/":                       http.StatusNotFound,
		"/sub/.htpasswd":               http.StatusNotFound,
		"/.well-known/.hidden/key.txt": http.StatusNotFound,
		"/escape-file":                 http.StatusNotFound,
		"/escape-dir/key.txt":          http.StatusNotFound,
		"/%2e%2e/outside/key.txt":      http.StatusNotFound,
		"/missing.txt":                 http.StatusNotFound,
	} {
		code, body := get(t, handler, path)
		if code != want {
			t.Errorf("GET %s: status %d, want %d", path, code, want)
		}
		if strings.Contains(body, "SECRET") {
			t.Errorf("GET %s leaked %q", path, body)
		}
	}
}

func TestSafeFileSystemHidesDotfilesInListings(t *testing.T) {
	handler := http.FileServer(NewSafeFileSystem(newFixture(t)))

	_, body := get(t, handler, "/")
	for _, hidden := range []string{".env", ".git"} {
		if strings.Contains(body, hidden) {
			t.Errorf("listing shows %q:\n%s", hidden, body)
		}
	}
	for _, visible := range []string{"public.txt", ".well-known", "sub/"} {
		if !strings.Contains(body, visible) {
			t.Errorf("listing misses %q:\n%s", visible, body)
		}
	}
}
