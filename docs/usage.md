---
title: Usage
weight: 3
---

### Creating a temporary directory

To create a temporary directory simply call `New`:

```go
func createTemporaryDirectory() error {
    dir, err := temporarydirectory.New()
    if err != nil {
        return err
    }
    return dir.Delete()
}
```

Import `github.com/spatie/temporary-directory-go`. By default, the temporary directory will be created in a randomly named directory in your system's temporary directory, usually `/tmp`.

### Naming your temporary directory

If you want to use a custom name for your temporary directory instead of a random name, pass `WithName`:

```go
func createNamedDirectory() (*temporarydirectory.Directory, error) {
    return temporarydirectory.New(temporarydirectory.WithName("my-directory"))
}
```

By default an error matching `fs.ErrExist` will be returned if a path already exists with the given name. You can override this behaviour by passing `Force` in combination with `WithName`:

```go
func replaceNamedDirectory() (*temporarydirectory.Directory, error) {
    return temporarydirectory.New(
        temporarydirectory.WithName("my-directory"),
        temporarydirectory.Force(),
    )
}
```

`Force` deletes the existing path and its contents. Use it only for a path you own.

### Setting a custom location for a temporary directory

You can set a custom location in which your temporary directory will be created by passing `WithLocation`:

```go
func createDirectoryAtLocation() (*temporarydirectory.Directory, error) {
    return temporarydirectory.New(temporarydirectory.WithLocation("/path/to/temporary-directories"))
}
```

### Setting custom permissions for a temporary directory

By default, the temporary directory will be created with permissions `0777`, filtered by the process umask. You can customize these permissions by passing `WithPermission`:

```go
func createPrivateDirectory() (*temporarydirectory.Directory, error) {
    return temporarydirectory.New(temporarydirectory.WithPermission(0700))
}
```

Use `0700` for private data. Windows uses inherited directory ACLs instead of Unix permission bits. The caller must delete directories returned by these functions when they are no longer needed.

### Determining paths within the temporary directory

You can use `PathFor` to determine the full path to a file or directory in the temporary directory:

```go
func dumpPath(dir *temporarydirectory.Directory) (string, error) {
    return dir.PathFor("dumps/datadump.dat")
}
```

`Path()` returns the directory itself. `PathFor` creates any needed subdirectories, but does not create the file. A child containing a dot is treated as a file path. Child paths must stay inside the temporary directory.

### Emptying a temporary directory

Use `Empty` to delete all the files inside the temporary directory:

```go
func emptyDirectory(dir *temporarydirectory.Directory) error {
    return dir.Empty()
}
```

### Deleting a temporary directory

Once you're done processing your temporary data you can delete the entire temporary directory using `Delete`. All files inside of it will be deleted:

```go
func deleteDirectory(dir *temporarydirectory.Directory) error {
    return dir.Delete()
}
```

### Deleting a temporary directory when the object is destroyed

Go has no deterministic destructor. Use `defer dir.Close()` to delete the directory when your function returns, including during panic unwinding:

```go
func handleTemporaryFiles() error {
    dir, err := temporarydirectory.New()
    if err != nil {
        return err
    }
    defer dir.Close()

    // Use the temporary directory.
    return nil
}
```

`Close` does the same work as `Delete`. A deferred call discards cleanup errors. Call `Close` explicitly if you need to handle them. Without `Close` or `Delete`, the directory is left on disk.
