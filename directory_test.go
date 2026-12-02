package temporarydirectory_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	temporarydirectory "github.com/spatie/temporary-directory-go"
)

func TestLifecycle(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "missing", "parent")
	d, err := temporarydirectory.New(temporarydirectory.WithLocation(parent+string(os.PathSeparator)), temporarydirectory.WithName(" custom "))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	if d.Name() != "custom" || d.Path() != filepath.Join(parent, "custom") || !d.Exists() {
		t.Fatalf("unexpected directory: %q", d.Path())
	}
	for _, test := range []struct {
		child string
		file  bool
	}{
		{"abc", false},
		{"/abc/123/xyz/", false},
		{"dumps/data.dat", true},
		{"dotted.dir/file.txt", true},
	} {
		path, err := d.PathFor(test.child)
		if err != nil {
			t.Fatal(err)
		}
		if test.file {
			if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("file unexpectedly created: %v", err)
			}
			if err := os.WriteFile(path, []byte("data"), 0600); err != nil {
				t.Fatal(err)
			}
		} else if info, err := os.Stat(path); err != nil || !info.IsDir() {
			t.Fatalf("directory not created: %v", err)
		}
	}
	if path, err := d.PathFor(""); err != nil || path != d.Path() {
		t.Fatalf("root path = %q, %v", path, err)
	}
	if err := d.Empty(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(d.Path())
	if err != nil || len(entries) != 0 {
		t.Fatalf("Empty left contents: %v, %v", entries, err)
	}
	if err := d.Delete(); err != nil {
		t.Fatal(err)
	}
	if d.Exists() {
		t.Fatal("directory still exists")
	}
	if err := d.Delete(); err != nil {
		t.Fatal(err)
	}
}

func TestGeneratedNamesAndDeferredCleanup(t *testing.T) {
	var paths []string
	func() {
		for range 2 {
			d, err := temporarydirectory.New()
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			if !d.Exists() || d.Name() == "" || strings.Contains(d.Name(), " ") {
				t.Fatalf("invalid generated name %q", d.Name())
			}
			paths = append(paths, d.Path())
		}
	}()
	if paths[0] == paths[1] {
		t.Fatal("generated names collided")
	}
	for _, path := range paths {
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("deferred cleanup failed: %v", err)
		}
	}
}

func TestRelativeLocationAndDottedParent(t *testing.T) {
	parent := t.TempDir()
	t.Chdir(parent)
	d, err := temporarydirectory.New(
		temporarydirectory.WithLocation("parent.with.dots"),
		temporarydirectory.WithName("first"),
		temporarydirectory.WithName("last"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if d.Path() != filepath.Join(parent, "parent.with.dots", "last") {
		t.Fatalf("unexpected path %q", d.Path())
	}
	t.Chdir(t.TempDir())
	path, err := d.PathFor("nested")
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatalf("dotted parent prevented directory creation: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(parent, "parent.with.dots", "last")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("cleanup followed changed working directory: %v", err)
	}
}

func TestExistingPaths(t *testing.T) {
	for _, file := range []bool{false, true} {
		t.Run(fmt.Sprint(file), func(t *testing.T) {
			parent := t.TempDir()
			path := filepath.Join(parent, "existing")
			marker := path
			if !file {
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
				marker = filepath.Join(path, "keep.txt")
			}
			if err := os.WriteFile(marker, []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
			options := []temporarydirectory.Option{temporarydirectory.WithLocation(parent), temporarydirectory.WithName("existing")}
			if _, err := temporarydirectory.New(options...); !errors.Is(err, fs.ErrExist) {
				t.Fatalf("collision error = %v", err)
			}
			if data, err := os.ReadFile(marker); err != nil || string(data) != "keep" {
				t.Fatalf("collision changed data: %q, %v", data, err)
			}
			d, err := temporarydirectory.New(append(options, temporarydirectory.Force())...)
			if err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(d.Path())
			if err != nil || len(entries) != 0 {
				t.Fatalf("Force did not replace contents: %v, %v", entries, err)
			}
		})
	}
}

func TestInvalidNamesAndPaths(t *testing.T) {
	for _, name := range []string{".", "..", " ../ ", "a/b", `a\b`, "a?b", "a%b", "a*b", "a:b", "a|b", `a"b`, "a<b", "a>b", "a\x00b"} {
		if _, err := temporarydirectory.New(temporarydirectory.WithName(name)); !errors.Is(err, temporarydirectory.ErrInvalidName) {
			t.Errorf("name %q: %v", name, err)
		}
	}
	d, err := temporarydirectory.New(temporarydirectory.WithLocation(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	for _, child := range []string{"..", "../escape", "a/../../escape", `a\..\escape`} {
		if _, err := d.PathFor(child); !errors.Is(err, temporarydirectory.ErrInvalidPath) {
			t.Errorf("path %q: %v", child, err)
		}
	}
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := temporarydirectory.New(temporarydirectory.WithLocation(filepath.Join(blocker, "child"))); err == nil {
		t.Fatal("creation below file succeeded")
	}
	if err := os.WriteFile(filepath.Join(d.Path(), "blocker"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := d.PathFor("blocker/child"); err == nil {
		t.Fatal("child below file succeeded")
	}
}

func TestPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses ACLs")
	}
	d, err := temporarydirectory.New(temporarydirectory.WithLocation(t.TempDir()), temporarydirectory.WithPermission(0700))
	if err != nil {
		t.Fatal(err)
	}
	child, err := d.PathFor("nested")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Empty(); err != nil {
		t.Fatal(err)
	}
	child, err = d.PathFor(filepath.Base(child))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{d.Path(), child} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0700 {
			t.Errorf("permissions %s = %o", path, info.Mode().Perm())
		}
	}
}

func TestSymlinks(t *testing.T) {
	outside := t.TempDir()
	marker := filepath.Join(outside, "keep.txt")
	if err := os.WriteFile(marker, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	d, err := temporarydirectory.New(temporarydirectory.WithLocation(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(d.Path(), "link")); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlink privilege unavailable: %v", err)
		}
		t.Fatal(err)
	}
	if _, err := d.PathFor("link/escape"); err == nil {
		t.Fatal("created directory through escaping symlink")
	}
	if err := os.Symlink(filepath.Join(outside, "missing"), filepath.Join(d.Path(), "broken")); err != nil {
		t.Fatal(err)
	}
	if err := d.Empty(); err != nil {
		t.Fatal(err)
	}
	if err := d.Delete(); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, d.Path()); err != nil {
		t.Fatal(err)
	}
	d, err = temporarydirectory.New(temporarydirectory.WithLocation(filepath.Dir(d.Path())), temporarydirectory.WithName(d.Name()), temporarydirectory.Force())
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Delete(); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "keep" {
		t.Fatalf("symlink target damaged: %q, %v", data, err)
	}
}

func ExampleNew() {
	dir, err := temporarydirectory.New()
	if err != nil {
		panic(err)
	}
	defer dir.Close()
	path, err := dir.PathFor("dumps/data.dat")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, []byte("temporary data"), 0600); err != nil {
		panic(err)
	}
	fmt.Println(dir.Exists())
	// Output: true
}
