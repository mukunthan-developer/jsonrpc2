package jsonrpc2_test

import (
	"context"
	"fmt"
	"net/http/httptest"

	"github.com/mukunthan-developer/jsonrpc2"
)

func ExampleServer_RegisterFunc() {
	type AddParams struct {
		A int `json:"a"`
		B int `json:"b"`
	}
	rpc := jsonrpc2.NewServer()
	if err := rpc.RegisterFunc("math.add", func(p AddParams) (int, error) {
		return p.A + p.B, nil
	}); err != nil {
		panic(err)
	}
	httpServer := httptest.NewServer(rpc)
	defer httpServer.Close()
	client := jsonrpc2.NewClient(httpServer.URL, httpServer.Client())
	var result int
	if err := client.Call(context.Background(), "math.add", AddParams{A: 20, B: 22}, &result); err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output: 42
}
