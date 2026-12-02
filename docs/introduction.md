---
title: Introduction
weight: 1
---

This package allows you to quickly create, use and delete a temporary directory in the system's temporary directory. It is the Go port of [spatie/temporary-directory](https://github.com/spatie/temporary-directory).

Here's a quick example on how to create a temporary directory and delete it:

```go
dir, err := temporarydirectory.New()
if err != nil {
    return err
}
defer dir.Close()

path, err := dir.PathFor("temporaryfile.txt")
if err != nil {
    return err
}
// Write temporary data to path.
_ = path
```

Import `github.com/spatie/temporary-directory-go` and place the example inside a function returning `error`.

You can customize the name, location, permissions and overwrite behaviour. Use `defer dir.Close()` for scope-based cleanup instead of PHP's `deleteWhenDestroyed()`.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
