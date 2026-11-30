package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"diegoc-agent/internal/schema"
	"diegoc-agent/internal/tools"
)

func TestAnthropicNativeSearchRoundTrip(t *testing.T) {
	count := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		var defs []map[string]interface{}
		_ = json.Unmarshal(body["tools"], &defs)
		if len(defs) != 2 || defs[0]["type"] != "tool_search_tool_bm25_20251119" || defs[1]["defer_loading"] != true {
			t.Errorf("wrong tools: %s", body["tools"])
		}
		if count == 1 {
			_, _ = w.Write([]byte(`{"content":[{"type":"server_tool_use","id":"srv1","name":"tool_search_tool_bm25","input":{"query":"read"}},{"type":"tool_search_tool_result","tool_use_id":"srv1","content":{"type":"tool_search_tool_search_result","tool_references":[{"type":"tool_reference","tool_name":"read_file"}]}},{"type":"tool_use","id":"call1","name":"read_file","input":{"path":"a"}}],"stop_reason":"tool_use"}`))
			return
		}
		if !strings.Contains(string(body["messages"]), `"tool_reference"`) || !strings.Contains(string(body["messages"]), `"tool_use_id":"call1"`) {
			t.Errorf("missing replay: %s", body["messages"])
		}
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"done"}],"stop_reason":"end_turn"}`))
	}))
	defer server.Close()
	c := NewAnthropicClient("key", server.URL, "model", RetryConfig{})
	c.NativeToolSearch = true
	list := []tools.Tool{&tools.ReadTool{}}
	history := []schema.Message{{Role: "user", Content: "read"}}
	first, err := c.Generate(context.Background(), history, list)
	if err != nil || len(first.ToolCalls) != 1 || first.ToolCalls[0].Function.Name != "read_file" {
		t.Fatalf("first: %#v %v", first, err)
	}
	history = append(history, schema.Message{Role: "assistant", Native: first.Native, ToolCalls: first.ToolCalls}, schema.Message{Role: "tool", ToolCallID: "call1", Content: "contents"})
	if _, err = c.Generate(context.Background(), history, list); err != nil {
		t.Fatal(err)
	}
}

func TestOpenAIResponsesNativeSearchRoundTrip(t *testing.T) {
	count := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		if r.URL.Path != "/v1/responses" {
			t.Errorf("wrong path %s", r.URL.Path)
		}
		var body map[string]json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&body)
		var defs []map[string]interface{}
		_ = json.Unmarshal(body["tools"], &defs)
		if len(defs) != 2 || defs[0]["type"] != "tool_search" || defs[1]["defer_loading"] != true {
			t.Errorf("wrong tools: %s", body["tools"])
		}
		if count == 1 {
			_, _ = w.Write([]byte(`{"status":"completed","output":[{"type":"tool_search_call","execution":"server","status":"completed","arguments":{"query":"read"}},{"type":"tool_search_output","execution":"server","status":"completed","tools":[]},{"type":"function_call","call_id":"call1","name":"read_file","arguments":"{\"path\":\"a\"}"}]}`))
			return
		}
		if !strings.Contains(string(body["input"]), `"tool_search_output"`) || !strings.Contains(string(body["input"]), `"function_call_output"`) {
			t.Errorf("missing replay: %s", body["input"])
		}
		_, _ = w.Write([]byte(`{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"done"}]}]}`))
	}))
	defer server.Close()
	c := NewOpenAIClient("key", server.URL, "model", RetryConfig{})
	c.NativeToolSearch = true
	list := []tools.Tool{&tools.ReadTool{}}
	history := []schema.Message{{Role: "user", Content: "read"}}
	first, err := c.Generate(context.Background(), history, list)
	if err != nil || len(first.ToolCalls) != 1 || first.ToolCalls[0].Function.Name != "read_file" {
		t.Fatalf("first: %#v %v", first, err)
	}
	history = append(history, schema.Message{Role: "assistant", Native: first.Native, ToolCalls: first.ToolCalls}, schema.Message{Role: "tool", ToolCallID: "call1", Content: "contents"})
	if _, err = c.Generate(context.Background(), history, list); err != nil {
		t.Fatal(err)
	}
}
