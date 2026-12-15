// Package jsonrpc2 implements the JSON-RPC 2.0 protocol over net/http using
// only the Go standard library.
//
// A Server provides a concurrency-safe method registry, typed function
// registration, middleware, notifications, batch requests, and protocol error
// handling. A Client provides calls and notifications over HTTP.
//
// The package does not depend on net/rpc or net/rpc/jsonrpc. It implements the
// JSON-RPC 2.0 request and response envelopes directly.
package jsonrpc2
