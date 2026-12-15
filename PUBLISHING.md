# Publishing

The module path is `github.com/mukunthan-developer/jsonrpc2`.

## Install the latest version

```bash
go get github.com/mukunthan-developer/jsonrpc2@latest
```

## Create and push a version tag

After cloning the repository:

```bash
git clone https://github.com/mukunthan-developer/jsonrpc2.git
cd jsonrpc2
git tag -a v0.1.0 -m "jsonrpc2 v0.1.0"
git push origin v0.1.0
```

Then request the Go module proxy to index the version:

```bash
GOPROXY=https://proxy.golang.org go list -m github.com/mukunthan-developer/jsonrpc2@v0.1.0
```

The package documentation is available at:

```
https://pkg.go.dev/github.com/mukunthan-developer/jsonrpc2
```

pkg.go.dev discovers public Go modules through the Go module proxy; it is not a source-code upload service. The first proxy fetch can take a little time.

Do not move or replace a published version tag. Use a new version for subsequent releases.
