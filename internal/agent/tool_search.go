package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"diegoc-agent/internal/permission"
	"diegoc-agent/internal/tools"
)

// EnableToolSearch exposes only the stable search and invocation interfaces.
// All registered tools remain available through the normal permission executor.
func (a *Agent) EnableToolSearch() {
	if a.deferredTools != nil {
		return
	}
	a.deferredTools = make(map[string]tools.Tool, len(a.Tools))
	for _, t := range a.Tools {
		a.deferredTools[t.Name()] = t
	}
	search := &toolSearch{owner: a}
	invoke := &toolInvoke{}
	a.Tools = []tools.Tool{search, invoke}
	a.toolByName[search.Name()] = search
	a.toolByName[invoke.Name()] = invoke
}

type toolSearch struct{ owner *Agent }

func (*toolSearch) Name() string { return "tool_search" }
func (*toolSearch) Description() string {
	return "Find available tools by English keywords or exact name. Returns names, descriptions and parameter schemas. Use tool_invoke to call them. An empty query lists tools; use offset to see later results."
}
func (*toolSearch) Parameters() map[string]interface{} {
	return map[string]interface{}{"type": "object", "properties": map[string]interface{}{"query": map[string]interface{}{"type": "string", "description": "Keywords describing the desired tool; empty lists tools."}, "limit": map[string]interface{}{"type": "integer", "description": "Maximum results (1-20; default 5)."}, "offset": map[string]interface{}{"type": "integer", "description": "Skip this many results (default 0)."}}, "required": []string{"query"}}
}
func (t *toolSearch) Execute(_ context.Context, args map[string]interface{}) (*tools.ToolResult, error) {
	query, _ := args["query"].(string)
	words := strings.FieldsFunc(strings.ToLower(query), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	limit := 5
	if n, ok := args["limit"].(float64); ok && n >= 1 && n <= 20 {
		limit = int(n)
	}
	offset := 0
	if n, ok := args["offset"].(float64); ok && n >= 0 && n <= 100000 {
		offset = int(n)
	}
	type match struct {
		name  string
		score int
	}
	var found []match
	for name, tool := range t.owner.deferredTools {
		score := 0
		n := strings.ToLower(name)
		d := strings.ToLower(tool.Description())
		for _, w := range words {
			if strings.Contains(n, w) {
				score += 3
			}
			if strings.Contains(d, w) {
				score++
			}
		}
		if len(words) == 0 || score > 0 {
			found = append(found, match{name, score})
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].score != found[j].score {
			return found[i].score > found[j].score
		}
		return found[i].name < found[j].name
	})
	if offset > len(found) {
		offset = len(found)
	}
	found = found[offset:]
	if len(found) > limit {
		found = found[:limit]
	}
	out := make([]map[string]interface{}, 0, len(found))
	for _, m := range found {
		tool := t.owner.deferredTools[m.name]
		out = append(out, map[string]interface{}{"name": tool.Name(), "description": tool.Description(), "parameters": tool.Parameters()})
	}
	data, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("encode tool search results: %w", err)
	}
	return &tools.ToolResult{Success: true, Content: string(data)}, nil
}
func (*toolSearch) CheckPermissions(map[string]interface{}, *permission.Context) permission.Decision {
	return permission.Decision{Behavior: permission.BehaviorALLOW}
}
func (*toolSearch) IsConcurrencySafe() bool { return true }
func (*toolSearch) IsReadOnly() bool        { return true }
func (*toolSearch) IsExternalTool() bool    { return false }

type toolInvoke struct{}

func (*toolInvoke) Name() string { return "tool_invoke" }
func (*toolInvoke) Description() string {
	return "Execute a tool found with tool_search, using its exact name and parameter schema. Normal permissions apply."
}
func (*toolInvoke) Parameters() map[string]interface{} {
	return map[string]interface{}{"type": "object", "properties": map[string]interface{}{"name": map[string]interface{}{"type": "string"}, "arguments": map[string]interface{}{"type": "object", "additionalProperties": true}}, "required": []string{"name", "arguments"}}
}
func (*toolInvoke) Execute(context.Context, map[string]interface{}) (*tools.ToolResult, error) {
	return nil, fmt.Errorf("tool_invoke must be dispatched by the agent")
}
func (*toolInvoke) CheckPermissions(map[string]interface{}, *permission.Context) permission.Decision {
	return permission.Decision{Behavior: permission.BehaviorDENY}
}
func (*toolInvoke) IsConcurrencySafe() bool { return false }
func (*toolInvoke) IsReadOnly() bool        { return false }
func (*toolInvoke) IsExternalTool() bool    { return false }
