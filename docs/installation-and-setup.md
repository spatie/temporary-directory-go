---
title: Installation and setup
weight: 2
---

You can install the package with Go 1.27 or newer:

```sh
go get github.com/spatie/temporary-directory-go@v0.1.0
```

Import the package as `temporarydirectory`:

```go
import "github.com/spatie/temporary-directory-go"
```

No framework, external binary or third-party Go module is required. Linux, macOS and Windows are tested in CI. Windows uses inherited ACLs rather than Unix permission bits.
