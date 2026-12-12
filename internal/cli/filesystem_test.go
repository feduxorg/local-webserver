package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// newFixture builds a served directory with a secret file next to it, outside.
func newFixture(t *testing.T) string {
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
		"env.txt":     ".env",
		"repo":        ".git",
		"chain":       "env.txt",
	}
	for name, target := range links {
		if err := os.Symlink(filepath.FromSlash(target), filepath.Join(served, name)); err != nil {
			t.Skipf("symlinks not available: %v", err)
		}
	}

	return served
}

func newSafeFiles(t *testing.T, directory string) http.FileSystem {
	t.Helper()

	files, err := NewSafeFileSystem(directory)
	if err != nil {
		t.Fatal(err)
	}

	return files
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
	handler := http.FileServer(newSafeFiles(t, newFixture(t)))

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
		"/env.txt":                     http.StatusNotFound,
		"/repo/config":                 http.StatusNotFound,
		"/repo/":                       http.StatusNotFound,
		"/chain":                       http.StatusNotFound,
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
	handler := http.FileServer(newSafeFiles(t, newFixture(t)))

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

// Site generators remove and recreate their output directory.
func TestSafeFileSystemFollowsRecreatedDirectory(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "site")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	handler := http.FileServer(newSafeFiles(t, directory))

	if err := os.Remove(directory); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "new.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}

	if code, body := get(t, handler, "/new.txt"); code != http.StatusOK || body != "new" {
		t.Errorf("GET /new.txt: %d %q", code, body)
	}
}

func TestSafeFileSystemServesNamesWhichAreNotUTF8(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows file names are UTF-16")
	}

	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "caf\xe9.txt"), []byte("latin1"), 0o644); err != nil {
		t.Skipf("file system refuses the name: %v", err)
	}

	if code, body := get(t, http.FileServer(newSafeFiles(t, directory)), "/caf%E9.txt"); code != http.StatusOK || body != "latin1" {
		t.Errorf("GET /caf%%E9.txt: %d %q", code, body)
	}
}

func TestSafeFileSystemRefusesMissingDirectory(t *testing.T) {
	if _, err := NewSafeFileSystem(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("no error for a missing directory")
	}
}
