---
title: Introduction
weight: 1
---

This package allows you to quickly create, use and delete a temporary directory in the system's temporary directory. It is the Go port of [spatie/temporary-directory](https://github.com/spatie/temporary-directory).

Here's a quick example on how to create a temporary directory and delete it:

```go
func writeTemporaryFile() error {
    dir, err := temporarydirectory.New()
    if err != nil {
        return err
    }
    defer dir.Close()

    if err := os.WriteFile(filepath.Join(dir.Path(), "temporaryfile.txt"), []byte("temporary data"), 0600); err != nil {
        return err
    }
    return dir.Close()
}
```

Import `os`, `path/filepath` and `github.com/spatie/temporary-directory-go`. The final `Close` returns cleanup errors. The deferred call provides best-effort cleanup if an earlier operation fails.

You can customize the name, location, permissions and overwrite behaviour. Use `defer dir.Close()` for scope-based cleanup instead of PHP's `deleteWhenDestroyed()`.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
