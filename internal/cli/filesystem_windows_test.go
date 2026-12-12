package cli

import (
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// shortName returns the 8.3 alias of the last element of path.
func shortName(t *testing.T, path string) string {
	t.Helper()

	long, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}

	buffer := make([]uint16, syscall.MAX_PATH)
	if _, err := syscall.GetShortPathName(long, &buffer[0], uint32(len(buffer))); err != nil {
		t.Fatal(err)
	}

	return filepath.Base(syscall.UTF16ToString(buffer))
}

// NTFS may give ".git" the alias "GIT~1", which does not start with a dot.
func TestSafeFileSystemHidesShortNames(t *testing.T) {
	directory := t.TempDir()
	if err := os.Mkdir(filepath.Join(directory, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, ".git", "config"), []byte("SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}

	alias := shortName(t, filepath.Join(directory, ".git"))
	if alias == ".git" {
		t.Skip("volume has no 8.3 names")
	}

	handler := http.FileServer(newSafeFiles(t, directory))
	for _, path := range []string{"/" + alias + "/config", "/" + alias + "/", `/sub\..\.git\config`} {
		if code, body := get(t, handler, path); code == http.StatusOK {
			t.Errorf("GET %s: %d %q", path, code, body)
		}
	}
}
