package jsonrpc2

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCallAndNotification(t *testing.T) {
	s := NewServer()
	if err := s.RegisterFunc("math.add", func(a, b int) int { return a + b }); err != nil {
		t.Fatal(err)
	}
	called := false
	if err := s.Register("event.ping", func(context.Context, json.RawMessage) (any, error) {
		called = true
		return nil, nil
	}); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s)
	defer ts.Close()
	client := NewClient(ts.URL, ts.Client())
	var got int
	if err := client.Call(context.Background(), "math.add", []int{19, 23}, &got); err != nil {
		t.Fatal(err)
	}
	if got != 42 { t.Fatalf("got %d, want 42", got) }
	if err := client.Notify(context.Background(), "event.ping", nil); err != nil { t.Fatal(err) }
	if !called { t.Fatal("notification handler was not called") }
}

func TestBatchAndMethodNotFound(t *testing.T) {
	s := NewServer()
	_ = s.RegisterFunc("echo", func(v string) string { return v })
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`[
		{"jsonrpc":"2.0","method":"echo","params":["hello"],"id":1},
		{"jsonrpc":"2.0","method":"missing","id":2},
		{"jsonrpc":"2.0","method":"echo","params":["notify"]}
	]`))
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK { t.Fatalf("status=%d", rec.Code) }
	var responses []map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &responses); err != nil { t.Fatal(err) }
	if len(responses) != 2 { t.Fatalf("got %d responses, want 2", len(responses)) }
	if string(responses[0]["result"]) != `"hello"` { t.Fatalf("unexpected first response: %s", rec.Body.String()) }
	var rpcErr RPCError
	if err := json.Unmarshal(responses[1]["error"], &rpcErr); err != nil { t.Fatal(err) }
	if rpcErr.Code != CodeMethodNotFound { t.Fatalf("code=%d", rpcErr.Code) }
}

func TestParseError(t *testing.T) {
	s := NewServer()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{")))
	if rec.Code != http.StatusOK { t.Fatalf("status=%d", rec.Code) }
	var response struct { Error RPCError `json:"error"` }
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil { t.Fatal(err) }
	if response.Error.Code != CodeParseError { t.Fatalf("code=%d", response.Error.Code) }
}
