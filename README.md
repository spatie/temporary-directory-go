# Quickly create, use and delete temporary directories in Go

[![Latest version](https://img.shields.io/github/v/release/spatie/temporary-directory-go?style=flat-square)](https://github.com/spatie/temporary-directory-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/temporary-directory-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/temporary-directory-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/temporary-directory-go.svg)](https://pkg.go.dev/github.com/spatie/temporary-directory-go)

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

Import `os`, `path/filepath` and `github.com/spatie/temporary-directory-go`.

## Support us

[<img src="https://spatie.be/github-ad-image/temporary-directory-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/temporary-directory-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer.

```sh
go get github.com/spatie/temporary-directory-go@v0.1.0
```

## Usage

```go
import "github.com/spatie/temporary-directory-go"

func createPrivateDirectory() (*temporarydirectory.Directory, error) {
    return temporarydirectory.New(
        temporarydirectory.WithName("my-directory"),
        temporarydirectory.WithLocation("/path/to/temporary-directories"),
        temporarydirectory.WithPermission(0700),
    )
}
```

The caller owns the returned directory and must close it. See the [documentation](https://spatie.be/docs/temporary-directory-go/v1/introduction) or [read it on GitHub](docs/introduction.md) for naming, force creation, paths, emptying and cleanup.

`New` replaces PHP's constructor followed by `create()` or `make()`. Options configure the directory before creation. `Path()` returns the root, while `PathFor()` creates child directories and returns their paths. `Empty()` removes contents, and `Delete()` or `Close()` removes the root too. Filesystem failures return Go errors.

Use `defer dir.Close()` instead of PHP's `deleteWhenDestroyed()`. Go garbage collection does not provide deterministic scope cleanup. Random names replace timestamp-based names. Creation permissions default to `0777`, subject to umask, matching PHP. Use `WithPermission(0700)` for private data. Windows uses inherited ACLs.

## Testing

```sh
go vet ./...
staticcheck ./...
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Alex Vanderbist](https://github.com/AlexVanderbist)
- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/temporary-directory-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
