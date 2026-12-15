package jsonrpc2

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync/atomic"
)

// Client is a small standard-library HTTP JSON-RPC 2.0 client.
type Client struct {
	endpoint string
	httpClient *http.Client
	nextID atomic.Uint64
}

// NewClient creates an HTTP JSON-RPC client. A nil HTTP client uses http.DefaultClient.
func NewClient(endpoint string, httpClient *http.Client) *Client {
	if httpClient == nil { httpClient = http.DefaultClient }
	return &Client{endpoint: endpoint, httpClient: httpClient}
}

// Call invokes a method and decodes its result into result. Pass nil when the caller does not need the result.
func (c *Client) Call(ctx context.Context, method string, params any, result any) error {
	id := c.nextID.Add(1)
	requestBody := struct {
		JSONRPC string `json:"jsonrpc"`
		Method string `json:"method"`
		Params any `json:"params,omitempty"`
		ID uint64 `json:"id"`
	}{JSONRPC:"2.0", Method:method, Params:params, ID:id}
	encoded, err := json.Marshal(requestBody)
	if err != nil { return fmt.Errorf("jsonrpc2: encode request: %w", err) }
	responseBody, status, err := c.post(ctx, encoded)
	if err != nil { return err }
	if status != http.StatusOK { return fmt.Errorf("jsonrpc2: unexpected HTTP status %d: %s", status, string(responseBody)) }
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(responseBody, &envelope); err != nil || envelope == nil { return fmt.Errorf("jsonrpc2: decode response: expected a JSON object") }
	var version string
	if err := json.Unmarshal(envelope["jsonrpc"], &version); err != nil || version != "2.0" { return fmt.Errorf("jsonrpc2: invalid response protocol version") }
	responseID, hasID := envelope["id"]
	if !hasID || string(bytes.TrimSpace(responseID)) != strconv.FormatUint(id, 10) { return fmt.Errorf("jsonrpc2: invalid response id or mismatched id") }
	resultRaw, hasResult := envelope["result"]
	errorRaw, hasError := envelope["error"]
	if hasResult == hasError { return fmt.Errorf("jsonrpc2: response must contain exactly one of result or error") }
	if hasError {
		var rpcErr RPCError
		if err := json.Unmarshal(errorRaw, &rpcErr); err != nil || rpcErr.Message == "" { return fmt.Errorf("jsonrpc2: invalid response error object") }
		return &rpcErr
	}
	if result != nil {
		if err := json.Unmarshal(resultRaw, result); err != nil { return fmt.Errorf("jsonrpc2: decode result: %w", err) }
	}
	return nil
}

// Notify sends a notification. Notifications have no id and therefore never receive a JSON-RPC response.
func (c *Client) Notify(ctx context.Context, method string, params any) error {
	requestBody := struct {
		JSONRPC string `json:"jsonrpc"`
		Method string `json:"method"`
		Params any `json:"params,omitempty"`
	}{JSONRPC:"2.0", Method:method, Params:params}
	encoded, err := json.Marshal(requestBody)
	if err != nil { return fmt.Errorf("jsonrpc2: encode notification: %w", err) }
	_, status, err := c.post(ctx, encoded)
	if err != nil { return err }
	if status < 200 || status >= 300 { return fmt.Errorf("jsonrpc2: unexpected HTTP status %d", status) }
	return nil
}

func (c *Client) post(ctx context.Context, body []byte) ([]byte, int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil { return nil, 0, fmt.Errorf("jsonrpc2: create HTTP request: %w", err) }
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	response, err := c.httpClient.Do(request)
	if err != nil { return nil, 0, fmt.Errorf("jsonrpc2: send HTTP request: %w", err) }
	defer response.Body.Close()
	const maxResponseBytes = 2 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil { return nil, response.StatusCode, fmt.Errorf("jsonrpc2: read HTTP response: %w", err) }
	if len(data) > maxResponseBytes { return nil, response.StatusCode, fmt.Errorf("jsonrpc2: HTTP response exceeds %d bytes", maxResponseBytes) }
	return data, response.StatusCode, nil
}
