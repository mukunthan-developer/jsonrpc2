package jsonrpc2

import "fmt"

// Standard JSON-RPC 2.0 protocol error codes.
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternalError  = -32603
)

// RPCError is a JSON-RPC 2.0 error object. Data is optional and may contain
// any value that encoding/json can marshal.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *RPCError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("JSON-RPC error %d: %s", e.Code, e.Message)
}

// NewRPCError creates an application-defined JSON-RPC error.
func NewRPCError(code int, message string, data any) *RPCError {
	return &RPCError{Code: code, Message: message, Data: data}
}

func parseError() *RPCError { return NewRPCError(CodeParseError, "Parse error", nil) }
func invalidRequestError() *RPCError { return NewRPCError(CodeInvalidRequest, "Invalid Request", nil) }
func methodNotFoundError(method string) *RPCError {
	return NewRPCError(CodeMethodNotFound, "Method not found", map[string]any{"method": method})
}
func invalidParamsError(message string) *RPCError {
	return NewRPCError(CodeInvalidParams, "Invalid params", message)
}
func internalError() *RPCError { return NewRPCError(CodeInternalError, "Internal error", nil) }
