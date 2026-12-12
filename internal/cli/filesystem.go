package cli

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// NewSafeFileSystem serves the files below directory. Hidden files are neither
// served nor listed, and os.Root refuses symlinks which leave the directory.
func NewSafeFileSystem(directory string) (http.FileSystem, error) {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}

	return safeFileSystem{directory: directory}, root.Close()
}

// isHidden reports whether any element of the path is a dotfile. ".well-known"
// is public by definition (RFC 8615).
func isHidden(name string) bool {
	return slices.ContainsFunc(strings.Split(name, "/"), func(element string) bool {
		return strings.HasPrefix(element, ".") && element != "." && element != ".well-known"
	})
}

type safeFileSystem struct {
	directory string
}

func (s safeFileSystem) Open(name string) (http.File, error) {
	file, err := s.open(name)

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

func (s safeFileSystem) open(name string) (*os.File, error) {
	relative := path.Clean("/" + name)[1:]
	if relative == "" {
		relative = "."
	}

	// On Windows a backslash separates elements, too, and would hide them from
	// isHidden.
	if isHidden(relative) || (filepath.Separator != '/' && strings.ContainsRune(relative, filepath.Separator)) {
		return nil, fs.ErrNotExist
	}

	// Opened per request: the directory may be removed and created again.
	root, err := os.OpenRoot(s.directory)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	file, err := root.Open(filepath.FromSlash(relative))
	if err != nil {
		return nil, err
	}

	if s.leadsToHidden(relative) {
		file.Close()
		return nil, fs.ErrNotExist
	}

	return file, nil
}

// leadsToHidden follows symlinks, "public.txt" may point to ".env". This is only
// about hiding, os.Root keeps the access inside of the directory.
func (s safeFileSystem) leadsToHidden(relative string) bool {
	base, err := filepath.EvalSymlinks(s.directory)
	if err != nil {
		return true
	}

	target, err := filepath.EvalSymlinks(filepath.Join(base, filepath.FromSlash(relative)))
	if err != nil {
		return true
	}

	resolved, err := filepath.Rel(base, target)

	return err != nil || isHidden(filepath.ToSlash(resolved))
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
