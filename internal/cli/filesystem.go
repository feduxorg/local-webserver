package cli

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
)

// NewSafeFileSystem serves the files below root. Hidden files are neither
// served nor listed, and os.Root refuses symlinks which leave the directory.
func NewSafeFileSystem(root *os.Root) http.FileSystem {
	return safeFileSystem{files: http.FS(root.FS())}
}

// isHidden reports whether any element of the path is a dotfile. ".well-known"
// is public by definition (RFC 8615).
func isHidden(name string) bool {
	return slices.ContainsFunc(strings.Split(name, "/"), func(element string) bool {
		return strings.HasPrefix(element, ".") && element != "." && element != ".well-known"
	})
}

type safeFileSystem struct {
	files http.FileSystem
}

func (s safeFileSystem) Open(name string) (http.File, error) {
	if isHidden(name) {
		return nil, fs.ErrNotExist
	}

	file, err := s.files.Open(name)

	if errors.Is(err, fs.ErrPermission) {
		return nil, err
	}

	// Everything else, including "path escapes from parent", is reported as
	// missing to not reveal what exists outside of the directory.
	if err != nil {
		return nil, fs.ErrNotExist
	}

	return safeFile{file}, nil
}

// safeFile removes hidden entries from directory listings. It deliberately only
// exposes http.File, so the file server cannot bypass Readdir.
type safeFile struct {
	http.File
}

func (f safeFile) Readdir(count int) ([]fs.FileInfo, error) {
	entries, err := f.File.Readdir(count)

	return slices.DeleteFunc(entries, func(entry fs.FileInfo) bool {
		return isHidden(entry.Name())
	}), err
}
