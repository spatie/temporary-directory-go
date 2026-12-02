// Package temporarydirectory quickly creates, uses and deletes temporary directories.
package temporarydirectory

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrInvalidName indicates a reserved name or invalid directory-name character.
var ErrInvalidName = errors.New("invalid directory name")

// ErrInvalidPath indicates a child path outside the temporary directory.
var ErrInvalidPath = errors.New("child path must stay inside the temporary directory")

// Option configures a directory before it is created.
type Option func(*Directory)

// Directory owns a temporary directory. It must not be copied or used concurrently
// with Empty, Delete or Close. Callers control cleanup explicitly, usually with defer.
type Directory struct {
	location   string
	name       string
	permission fs.FileMode
	force      bool
	path       string
}

// WithLocation sets the parent directory. Empty selects os.TempDir().
func WithLocation(location string) Option {
	return func(d *Directory) { d.location = strings.TrimRight(location, " \t\r\n") }
}

// WithName sets a custom name. Empty requests a random name.
func WithName(name string) Option {
	return func(d *Directory) { d.name = strings.TrimSpace(name) }
}

// WithPermission sets creation permissions, filtered by the process umask.
// The default is 0777, matching PHP. Windows uses inherited ACLs instead.
func WithPermission(permission fs.FileMode) Option {
	return func(d *Directory) { d.permission = permission.Perm() }
}

// Force replaces an existing named path, including its contents.
// A symbolic link is removed without deleting its target.
func Force() Option {
	return func(d *Directory) { d.force = true }
}

// New creates a directory and any missing parents. An existing named path fails
// with an error matching fs.ErrExist unless Force is supplied.
func New(options ...Option) (*Directory, error) {
	d := &Directory{permission: 0777}
	for _, option := range options {
		option(d)
	}
	if d.name == "." || d.name == ".." || strings.ContainsAny(d.name, "\\/?%*:|\"<>\x00") {
		return nil, fmt.Errorf("%w: %q", ErrInvalidName, d.name)
	}
	if d.name == "" {
		d.name = rand.Text()
	}
	if d.location == "" {
		d.location = os.TempDir()
	}
	location, err := filepath.Abs(d.location)
	if err != nil {
		return nil, err
	}
	d.path = filepath.Join(location, d.name)
	if err := os.MkdirAll(location, d.permission); err != nil {
		return nil, err
	}
	if d.force {
		if err := os.RemoveAll(d.path); err != nil {
			return nil, err
		}
	}
	if err := os.Mkdir(d.path, d.permission); err != nil {
		return nil, err
	}
	return d, nil
}

// Path returns the absolute root path without changing the filesystem.
func (d *Directory) Path() string { return d.path }

// Name returns the configured or generated directory name.
func (d *Directory) Name() string { return d.name }

// PathFor returns a child path and creates its directories. As in PHP, a child
// containing a dot is treated as a file path and only its parent is created.
// Leading and trailing slashes are stripped. Parent traversal is rejected.
// Directory creation is confined using os.Root, including across symbolic links.
// The returned string is not a sandbox for subsequent caller filesystem calls.
func (d *Directory) PathFor(child string) (string, error) {
	child = strings.Trim(child, "/")
	if child == "" {
		return d.path, nil
	}
	if !filepath.IsLocal(child) {
		return "", fmt.Errorf("%w: %q", ErrInvalidPath, child)
	}
	for _, component := range strings.FieldsFunc(child, func(r rune) bool { return r == '/' || r == '\\' }) {
		if component == ".." {
			return "", fmt.Errorf("%w: %q", ErrInvalidPath, child)
		}
	}
	root, err := os.OpenRoot(d.path)
	if err != nil {
		return "", err
	}
	defer root.Close()
	directory := child
	if strings.Contains(child, ".") {
		directory = filepath.Dir(child)
	}
	if err := root.MkdirAll(directory, d.permission); err != nil {
		return "", err
	}
	return filepath.Join(d.path, child), nil
}

// Exists reports whether the root exists. Use os.Stat for diagnostic errors.
func (d *Directory) Exists() bool {
	_, err := os.Stat(d.path)
	return err == nil
}

// Empty deletes all contents and recreates the root with configured permissions.
func (d *Directory) Empty() error {
	if err := d.Delete(); err != nil {
		return err
	}
	return os.MkdirAll(d.path, d.permission)
}

// Delete removes the directory and its contents without following symbolic links.
// Removing an absent directory succeeds. A zero-value Directory owns nothing.
func (d *Directory) Delete() error { return os.RemoveAll(d.path) }

// Close implements io.Closer by deleting the directory. It is safe to call again.
// Use defer d.Close() for scope-based cleanup, or call Close to inspect its error.
func (d *Directory) Close() error { return d.Delete() }
