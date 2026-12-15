package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mukunthan-developer/jsonrpc2"
)

func main() {
	client:=jsonrpc2.NewClient("http://localhost:8080/rpc",nil)
	ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second); defer cancel()
	var sum int
	if err:=client.Call(ctx,"math.add",map[string]int{"a":20,"b":22},&sum); err!=nil { log.Fatal(err) }
	fmt.Printf("math.add result: %d\n",sum)
	if err:=client.Notify(ctx,"system.ping",nil); err!=nil { log.Fatal(err) }
}
