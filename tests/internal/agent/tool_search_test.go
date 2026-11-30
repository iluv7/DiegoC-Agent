package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diegoc-agent/internal/permission"
	"diegoc-agent/internal/schema"
	"diegoc-agent/internal/tools"
)

func TestDeferredToolsSearchAndPermission(t *testing.T) {
	executed := false
	target := &executorTestTool{name: "remote_delete", decision: permission.Decision{Behavior: permission.BehaviorDENY, Message: "denied"}, run: func(context.Context, map[string]interface{}) (*tools.ToolResult, error) {
		executed = true
		return &tools.ToolResult{Success: true}, nil
	}}
	a := executorTestAgent(nil, target)
	a.deferredTools = map[string]tools.Tool{target.Name(): target}
	search := &toolSearch{owner: a}
	a.Tools = []tools.Tool{search, &toolInvoke{}}
	a.toolByName[search.Name()] = search
	a.toolByName["tool_invoke"] = &toolInvoke{}
	result, err := search.Execute(context.Background(), map[string]interface{}{"query": "delete"})
	if err != nil || !strings.Contains(result.Content, "remote_delete") || !strings.Contains(result.Content, "parameters") {
		t.Fatalf("unexpected search: %#v %v", result, err)
	}
	call := executorTestCall("1", "tool_invoke", map[string]interface{}{"name": "remote_delete", "arguments": map[string]interface{}{}})
	if err := a.executor.executeCalls(context.Background(), []schema.ToolCall{call}, nil, nil); err != nil {
		t.Fatal(err)
	}
	content, _ := a.Messages[len(a.Messages)-1].Content.(string)
	if executed || !strings.Contains(content, "denied") {
		t.Fatal("deferred tool bypassed its permission decision")
	}
	child := a.cloneConversation()
	if child.Tools[0].(*toolSearch).owner != child {
		t.Fatal("search retained parent owner")
	}
	if child.deferredTools["remote_delete"] == nil {
		t.Fatal("deferred tools not inherited")
	}
	delete(child.deferredTools, "remote_delete")
	if a.deferredTools["remote_delete"] == nil {
		t.Fatal("clone shares registry")
	}
}

func TestDeferredToolInvocationUsesOriginalArguments(t *testing.T) {
	var got map[string]interface{}
	target := &executorTestTool{name: "remote_read", decision: permission.Decision{Behavior: permission.BehaviorALLOW}, run: func(_ context.Context, args map[string]interface{}) (*tools.ToolResult, error) {
		got = args
		return &tools.ToolResult{Success: true, Content: "ok"}, nil
	}}
	a := executorTestAgent(nil, target)
	a.deferredTools = map[string]tools.Tool{target.Name(): target}
	a.toolByName["tool_invoke"] = &toolInvoke{}
	call := executorTestCall("1", "tool_invoke", map[string]interface{}{"name": target.Name(), "arguments": map[string]interface{}{"path": "example"}})
	if err := a.executor.executeCalls(context.Background(), []schema.ToolCall{call}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got["path"] != "example" {
		t.Fatalf("wrong arguments: %#v", got)
	}
	if a.Messages[len(a.Messages)-1].ToolCallID != "1" {
		t.Fatal("tool result lost its call ID")
	}
}

func TestAllToolsDeferredAndForkOwnerRebound(t *testing.T) {
	a := New(nil, "system", 10, 1000, []tools.Tool{&tools.ReadTool{}, &tools.WriteTool{}})
	a.EnableToolSearch()
	m := NewForkManager(context.Background())
	defer m.Close()
	a.EnableForks(m)
	if len(a.Tools) != 2 || a.Tools[0].Name() != "tool_search" || a.Tools[1].Name() != "tool_invoke" {
		t.Fatalf("unstable visible tools: %#v", a.Tools)
	}
	for _, name := range []string{"read_file", "write_file", "Agent"} {
		if a.deferredTools[name] == nil {
			t.Fatalf("missing %s", name)
		}
	}
	child := a.cloneConversation()
	if child.deferredTools["Agent"].(*ForkTool).owner != child {
		t.Fatal("fork tool bound to parent")
	}
	if child.Tools[0].(*toolSearch).owner != child {
		t.Fatal("search bound to parent")
	}
	if a.Tools[0].Name() != child.Tools[0].Name() || a.Tools[1].Name() != child.Tools[1].Name() {
		t.Fatal("fork changed visible schema")
	}
}

func TestDeferredWriteRespectsPlanAndRewind(t *testing.T) {
	dir := t.TempDir()
	a := New(nil, "system", 10, 1000, []tools.Tool{&tools.WriteTool{WorkspaceDir: dir}})
	a.EnableToolSearch()
	a.PermissionCtx.Mode = permission.ModeBypass
	a.AddUserMessage("write")
	call := executorTestCall("1", "tool_invoke", map[string]interface{}{"name": "write_file", "arguments": map[string]interface{}{"path": "file", "content": "hello"}})
	a.SetPlanMode(true)
	if err := a.executor.executeCalls(context.Background(), []schema.ToolCall{call}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "file")); !os.IsNotExist(err) {
		t.Fatal("plan mode allowed write")
	}
	a.SetPlanMode(false)
	if err := a.executor.executeCalls(context.Background(), []schema.ToolCall{call}, nil, nil); err != nil {
		t.Fatal(err)
	}
	requireFile(t, filepath.Join(dir, "file"), "hello")
	if _, err := a.Rewind(1, "files"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "file")); !os.IsNotExist(err) {
		t.Fatal("rewind did not remove file")
	}
}
