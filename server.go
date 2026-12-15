package jsonrpc2

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
)

// Handler handles one JSON-RPC method call. params is the raw JSON value from the request; it is nil when omitted.
type Handler func(ctx context.Context, params json.RawMessage) (any, error)
type Middleware func(next Handler) Handler
type ServerOption func(*Server)

func WithMaxBatchSize(size int) ServerOption {
	return func(s *Server) { if size > 0 { s.maxBatchSize = size } }
}
func WithMaxRequestBytes(size int64) ServerOption {
	return func(s *Server) { if size > 0 { s.maxRequestBytes = size } }
}

// Server implements JSON-RPC 2.0 over net/http and is safe for concurrent use.
type Server struct {
	mu sync.RWMutex
	methods map[string]Handler
	middleware []Middleware
	maxBatchSize int
	maxRequestBytes int64
}

func NewServer(options ...ServerOption) *Server {
	s := &Server{methods:make(map[string]Handler), maxBatchSize:100, maxRequestBytes:1<<20}
	for _, option := range options { if option != nil { option(s) } }
	return s
}

func (s *Server) Register(method string, handler Handler) error {
	method = strings.TrimSpace(method)
	if method == "" { return errors.New("jsonrpc2: method name cannot be empty") }
	if strings.HasPrefix(method, "rpc.") { return errors.New("jsonrpc2: method names beginning with rpc. are reserved") }
	if handler == nil { return errors.New("jsonrpc2: handler cannot be nil") }
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.methods[method]; exists { return fmt.Errorf("jsonrpc2: method %q is already registered", method) }
	s.methods[method] = handler
	return nil
}

func (s *Server) RegisterFunc(method string, fn any) error {
	handler, err := makeReflectHandler(fn)
	if err != nil { return fmt.Errorf("jsonrpc2: register %q: %w", method, err) }
	return s.Register(method, handler)
}

func (s *Server) Unregister(method string) bool {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.methods[method]; !exists { return false }
	delete(s.methods, method); return true
}

func (s *Server) Use(middleware ...Middleware) {
	s.mu.Lock(); defer s.mu.Unlock()
	for _, item := range middleware { if item != nil { s.middleware = append(s.middleware, item) } }
}

func (s *Server) Methods() []string {
	s.mu.RLock(); defer s.mu.RUnlock()
	methods := make([]string,0,len(s.methods))
	for method := range s.methods { methods = append(methods,method) }
	sort.Strings(methods); return methods
}

type request struct { method string; params json.RawMessage; id json.RawMessage; notification bool }
type response struct {
	JSONRPC string `json:"jsonrpc"`
	Result json.RawMessage `json:"result,omitempty"`
	Error *RPCError `json:"error,omitempty"`
	ID json.RawMessage `json:"id"`
}

func successResponse(id json.RawMessage, result any) *response {
	encoded, err := json.Marshal(result)
	if err != nil { return errorResponse(id, internalError()) }
	if encoded == nil { encoded = json.RawMessage("null") }
	return &response{JSONRPC:"2.0", Result:encoded, ID:normalizedID(id)}
}
func errorResponse(id json.RawMessage, rpcErr *RPCError) *response {
	if rpcErr == nil { rpcErr = internalError() }
	if _, err := json.Marshal(rpcErr); err != nil { rpcErr = internalError() }
	return &response{JSONRPC:"2.0", Error:rpcErr, ID:normalizedID(id)}
}
func normalizedID(id json.RawMessage) json.RawMessage {
	if len(id)==0 { return json.RawMessage("null") }; return id
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { w.Header().Set("Allow",http.MethodPost); http.Error(w,"JSON-RPC requires HTTP POST",http.StatusMethodNotAllowed); return }
	body := http.MaxBytesReader(w,r.Body,s.maxRequestBytes); defer body.Close()
	raw, err := io.ReadAll(body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err,&tooLarge) { http.Error(w,"JSON-RPC request body too large",http.StatusRequestEntityTooLarge); return }
		s.writeResponse(w,errorResponse(nil,parseError())); return
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed)==0 || !json.Valid(trimmed) { s.writeResponse(w,errorResponse(nil,parseError())); return }
	if trimmed[0]=='[' {
		var batch []json.RawMessage
		if err:=json.Unmarshal(trimmed,&batch); err!=nil { s.writeResponse(w,errorResponse(nil,parseError())); return }
		if len(batch)==0 || len(batch)>s.maxBatchSize { s.writeResponse(w,errorResponse(nil,invalidRequestError())); return }
		responses:=make([]response,0,len(batch))
		for _,item:=range batch { itemResponse,shouldRespond:=s.handle(r.Context(),item); if shouldRespond { responses=append(responses,*itemResponse) } }
		if len(responses)==0 { w.WriteHeader(http.StatusNoContent); return }
		s.writeResponse(w,responses); return
	}
	itemResponse,shouldRespond:=s.handle(r.Context(),trimmed)
	if !shouldRespond { w.WriteHeader(http.StatusNoContent); return }
	s.writeResponse(w,itemResponse)
}

func (s *Server) writeResponse(w http.ResponseWriter,value any) {
	encoded,err:=json.Marshal(value)
	if err!=nil { encoded,_=json.Marshal(errorResponse(nil,internalError())) }
	encoded=append(encoded,'\n'); w.Header().Set("Content-Type","application/json"); w.WriteHeader(http.StatusOK); _,_=w.Write(encoded)
}

func (s *Server) handle(ctx context.Context,raw json.RawMessage)(*response,bool) {
	req,parseErr:=parseRequest(raw)
	if parseErr!=nil { return errorResponse(nil,parseErr),true }
	handler,exists,lookupErr:=s.lookup(req.method)
	if lookupErr!=nil { if req.notification { return nil,false }; return errorResponse(req.id,internalError()),true }
	if !exists { if req.notification { return nil,false }; return errorResponse(req.id,methodNotFoundError(req.method)),true }
	result,err:=callHandler(ctx,handler,req.params)
	if req.notification { return nil,false }
	if err!=nil {
		var rpcErr *RPCError
		if errors.As(err,&rpcErr)&&rpcErr!=nil { return errorResponse(req.id,rpcErr),true }
		return errorResponse(req.id,internalError()),true
	}
	return successResponse(req.id,result),true
}

func (s *Server) lookup(method string)(handler Handler,exists bool,err error) {
	defer func(){ if recovered:=recover(); recovered!=nil { handler=nil; exists=false; err=fmt.Errorf("middleware setup panic: %v",recovered) } }()
	s.mu.RLock(); handler,exists=s.methods[method]; middleware:=append([]Middleware(nil),s.middleware...); s.mu.RUnlock()
	if !exists { return nil,false,nil }
	for i:=len(middleware)-1;i>=0;i-- { handler=middleware[i](handler) }
	return handler,true,nil
}

func callHandler(ctx context.Context,handler Handler,params json.RawMessage)(result any,err error) {
	defer func(){ if recovered:=recover(); recovered!=nil { result=nil; err=fmt.Errorf("handler panic: %v",recovered) } }()
	return handler(ctx,params)
}

func parseRequest(raw json.RawMessage)(*request,*RPCError) {
	var object map[string]json.RawMessage
	if err:=json.Unmarshal(raw,&object); err!=nil||object==nil { return nil,invalidRequestError() }
	var version string
	if value,ok:=object["jsonrpc"]; !ok||json.Unmarshal(value,&version)!=nil||version!="2.0" { return nil,invalidRequestError() }
	var method string
	if value,ok:=object["method"]; !ok||json.Unmarshal(value,&method)!=nil||method=="" { return nil,invalidRequestError() }
	params:=object["params"]
	if len(params)>0 { trimmed:=bytes.TrimSpace(params); if len(trimmed)==0||(trimmed[0]!='{'&&trimmed[0]!='[') { return nil,invalidRequestError() } }
	id,hasID:=object["id"]; if hasID&&!validID(id) { return nil,invalidRequestError() }
	return &request{method:method,params:params,id:id,notification:!hasID},nil
}

func validID(raw json.RawMessage) bool {
	trimmed:=bytes.TrimSpace(raw); if len(trimmed)==0 { return false }
	if bytes.Equal(trimmed,[]byte("null"))||trimmed[0]=='"' { return true }
	return (trimmed[0]>='0'&&trimmed[0]<='9')||trimmed[0]=='-'
}

func NewHTTPHandler(server *Server) http.Handler { return server }
