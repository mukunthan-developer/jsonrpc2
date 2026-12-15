# jsonrpc2

A dependency-free JSON-RPC 2.0 implementation for Go, with an HTTP server and client built entirely on the Go standard library.

## Features

- JSON-RPC 2.0 request and response envelopes.
- Named object and positional array parameters.
- Notifications and batch requests.
- Standard protocol errors and application-defined errors.
- Concurrent-safe method registration and middleware.
- Typed function registration through reflection.
- Context propagation and panic recovery.
- Configurable request-body and batch-size limits.
- Standard-library HTTP client.
- No third-party dependencies.

## Requirements

Go 1.20 or newer.

## Install

```bash
go get github.com/mukunthan-developer/jsonrpc2@v0.1.0
```

## Quick start

```go
package main

import (
    "net/http"
    "github.com/mukunthan-developer/jsonrpc2"
)

type AddParams struct {
    A int `json:"a"`
    B int `json:"b"`
}

func main() {
    rpc := jsonrpc2.NewServer()
    if err := rpc.RegisterFunc("math.add", func(p AddParams) (int, error) {
        return p.A + p.B, nil
    }); err != nil {
        panic(err)
    }
    http.Handle("/rpc", rpc)
    panic(http.ListenAndServe(":8080", nil))
}
```

Call it:

```bash
curl -s http://localhost:8080/rpc \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"math.add","params":{"a":2,"b":3},"id":1}'
```

Response:

```json
{"jsonrpc":"2.0","result":5,"id":1}
```

## API

- `NewServer(options ...ServerOption) *Server`
- `(*Server).Register(method string, handler Handler) error`
- `(*Server).RegisterFunc(method string, fn any) error`
- `(*Server).Use(middleware ...Middleware)`
- `(*Server).Unregister(method string) bool`
- `(*Server).Methods() []string`
- `NewClient(endpoint string, httpClient *http.Client) *Client`
- `(*Client).Call(ctx, method, params, result) error`
- `(*Client).Notify(ctx, method, params) error`

See the examples and Go doc comments for details.

## Security

Use TLS in production, authenticate and authorize callers, keep request limits enabled, and apply rate limiting at the edge or in middleware. Do not expose internal errors or secrets to remote clients.

## License

MIT.
