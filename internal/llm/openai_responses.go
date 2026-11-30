package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"diegoc-agent/internal/schema"
	"diegoc-agent/internal/tools"
)

// generateResponses uses hosted tool search. The whole ordered output is
// replayed on the next request, including the server's search items.
func (c *OpenAIClient) generateResponses(ctx context.Context, messages []schema.Message, toolList []tools.Tool) (*schema.LLMResponse, error) {
	input := make([]interface{}, 0, len(messages))
	for _, m := range messages {
		if m.Role == "assistant" && len(m.Native) > 0 {
			var items []json.RawMessage
			if err := json.Unmarshal(m.Native, &items); err != nil {
				return nil, fmt.Errorf("invalid Responses history: %w", err)
			}
			for _, item := range items {
				input = append(input, item)
			}
			continue
		}
		if m.Role == "tool" {
			input = append(input, map[string]interface{}{"type": "function_call_output", "call_id": m.ToolCallID, "output": m.Content})
			continue
		}
		input = append(input, map[string]interface{}{"role": m.Role, "content": m.Content})
	}
	body := map[string]interface{}{"model": c.model, "input": input, "store": false}
	if len(toolList) > 0 {
		definitions := []map[string]interface{}{{"type": "tool_search"}}
		for _, t := range toolList {
			definitions = append(definitions, map[string]interface{}{"type": "function", "name": t.Name(), "description": t.Description(), "parameters": t.Parameters(), "defer_loading": true, "strict": false})
		}
		body["tools"] = definitions
	}
	base := strings.TrimSuffix(c.apiBase, "/")
	if !strings.HasSuffix(base, "/v1") {
		base += "/v1"
	}
	return c.transport.generate(ctx, base+"/responses", http.Header{"Authorization": {"Bearer " + c.apiKey}}, body, c.parseResponses)
}

func (c *OpenAIClient) parseResponses(data []byte) (*schema.LLMResponse, error) {
	var raw struct {
		Output json.RawMessage `json:"output"`
		Status string          `json:"status"`
		Error  json.RawMessage `json:"error"`
		Usage  *struct {
			Input  int `json:"input_tokens"`
			Output int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	if raw.Status == "failed" || raw.Status == "incomplete" {
		return nil, fmt.Errorf("Responses API %s: %s", raw.Status, raw.Error)
	}
	var items []struct {
		Type      string          `json:"type"`
		CallID    string          `json:"call_id"`
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
		Content   []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw.Output, &items); err != nil {
		return nil, fmt.Errorf("invalid Responses output: %w", err)
	}
	var content strings.Builder
	var calls []schema.ToolCall
	for _, item := range items {
		switch item.Type {
		case "message":
			for _, block := range item.Content {
				if block.Type == "output_text" {
					content.WriteString(block.Text)
				}
			}
		case "function_call":
			var args map[string]interface{}
			var encoded string
			if err := json.Unmarshal(item.Arguments, &encoded); err != nil {
				return nil, fmt.Errorf("invalid arguments for %s: %w", item.Name, err)
			}
			if err := json.Unmarshal([]byte(encoded), &args); err != nil {
				return nil, fmt.Errorf("invalid arguments for %s: %w", item.Name, err)
			}
			calls = append(calls, schema.ToolCall{ID: item.CallID, Type: "function", Function: schema.FunctionCall{Name: item.Name, Arguments: args}})
		}
	}
	var usage *schema.TokenUsage
	if raw.Usage != nil {
		usage = &schema.TokenUsage{PromptTokens: raw.Usage.Input, CompletionTokens: raw.Usage.Output, TotalTokens: raw.Usage.Input + raw.Usage.Output}
	}
	return &schema.LLMResponse{Native: raw.Output, Content: content.String(), ToolCalls: calls, FinishReason: raw.Status, Usage: usage}, nil
}
