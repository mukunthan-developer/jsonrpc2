package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mukunthan-developer/jsonrpc2"
)

type AddParams struct { A int `json:"a"`; B int `json:"b"` }
type UserParams struct { ID int `json:"id"` }
type User struct { ID int `json:"id"`; Name string `json:"name"` }

func main() {
	rpc := jsonrpc2.NewServer(jsonrpc2.WithMaxBatchSize(100), jsonrpc2.WithMaxRequestBytes(1<<20))
	if err := rpc.RegisterFunc("math.add", func(params AddParams) (int,error) { return params.A+params.B,nil }); err != nil { log.Fatal(err) }
	if err := rpc.RegisterFunc("user.get", func(ctx context.Context, params UserParams) (User,error) {
		if params.ID<=0 { return User{},jsonrpc2.NewRPCError(jsonrpc2.CodeInvalidParams,"id must be positive",nil) }
		return User{ID:params.ID,Name:"Ada Lovelace"},nil
	}); err != nil { log.Fatal(err) }
	if err := rpc.Register("system.ping",func(context.Context,json.RawMessage)(any,error) {
		return map[string]any{"ok":true,"time":time.Now().UTC().Format(time.RFC3339)},nil
	}); err != nil { log.Fatal(err) }
	rpc.Use(func(next jsonrpc2.Handler) jsonrpc2.Handler {
		return func(ctx context.Context,params json.RawMessage)(any,error) { log.Printf("JSON-RPC method invoked"); return next(ctx,params) }
	})
	mux:=http.NewServeMux(); mux.Handle("/rpc",rpc)
	addr:=os.Getenv("JSONRPC_ADDR"); if addr=="" { addr=":8080" }
	server:=&http.Server{Addr:addr,Handler:mux,ReadHeaderTimeout:5*time.Second}
	shutdown:=make(chan os.Signal,1); signal.Notify(shutdown,os.Interrupt,syscall.SIGTERM)
	go func(){ <-shutdown; ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second); defer cancel(); if err:=server.Shutdown(ctx); err!=nil { log.Printf("HTTP shutdown: %v",err) } }()
	log.Printf("JSON-RPC 2.0 server listening at http://localhost%s/rpc",server.Addr)
	if err:=server.ListenAndServe(); err!=nil&&err!=http.ErrServerClosed { log.Fatal(err) }
}
