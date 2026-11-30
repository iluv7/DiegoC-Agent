package agent

import (
	"encoding/json"

	"diegoc-agent/internal/permission"
	"diegoc-agent/internal/schema"
	"diegoc-agent/internal/tools"
)

type sessionCloneKind uint8

const (
	foregroundSessionClone sessionCloneKind = iota
	backgroundTaskClone
)

func (a *Agent) cloneConversation() *Agent {
	return a.cloneSession(foregroundSessionClone, a.forks, "")
}

// cloneSession is the allowlist of state inherited by new sessions. The client
// and ordinary tool instances remain shared, while message data, permission
// rules, tool registries and owner-bound Agent tools are copied or rebound.
//
// NewWithPermission gives both kinds fresh execution/approval state, accounting,
// checkpoints, inboxes, logger and goal state. Unlisted runtime fields retain
// constructor defaults. Plan mode is derived from the copied permission context;
// its rendered system message travels with the inherited history below.
func (a *Agent) cloneSession(kind sessionCloneKind, forks *ForkManager, task string) *Agent {
	child := NewWithPermission(a.LLM, a.SystemPrompt, a.MaxSteps, a.TokenLimit,
		append([]tools.Tool(nil), a.Tools...), copyPermission(a.PermissionCtx))
	if a.deferredTools != nil {
		child.deferredTools = make(map[string]tools.Tool, len(a.deferredTools))
		for name, tool := range a.deferredTools {
			if name == "Agent" {
				tool = &ForkTool{owner: child}
			}
			child.deferredTools[name] = tool
			child.toolByName[name] = tool
		}
		for i, tool := range child.Tools {
			if tool.Name() == "tool_search" {
				bound := &toolSearch{owner: child}
				child.Tools[i] = bound
				child.toolByName[bound.Name()] = bound
			}
		}
	}
	child.compressedSummary = a.compressedSummary
	child.contextLimit = a.contextLimit
	child.compactLanguage = a.compactLanguage
	child.skipNextTokenCheck = true // Preserve the inherited API prefix on the first request.
	child.forks = forks

	switch kind {
	case foregroundSessionClone:
		// Foreground conversations keep the exact history and can themselves
		// fork. They inherit repair/evaluator settings, but no active goal.
		child.Messages = cloneMessages(a.Messages)
		if a.memoryManager != nil {
			child.compressedSummary = a.memoryManager.CompressedSummary()
		}
		child.needsToolRepair = a.needsToolRepair
		child.goalConfig = a.goalConfig
	case backgroundTaskClone:
		// Workers retain their existing cached-summary source and batch
		// snapshot, then pair pending tool calls before adding the task.
		history := a.Messages
		if a.forkBatch != nil {
			history = a.forkBatch
		}
		child.Messages = buildForkMessages(history, task)
		child.isFork = true
	default:
		panic("unknown session clone kind")
	}

	for i, tool := range child.Tools {
		if tool.Name() == "Agent" {
			bound := &ForkTool{owner: child}
			child.Tools[i] = bound
			child.toolByName[bound.Name()] = bound
		}
	}
	child.SetMiddlewareFactories(a.middlewareFactories...)
	return child
}

func copyPermission(source permission.Context) permission.Context {
	data, _ := json.Marshal(source)
	target := permission.NewContext()
	_ = json.Unmarshal(data, &target)
	return target
}

// buildForkMessages leaves every historical message intact, pairs any pending
// tool calls with identical placeholders, and puts the unique task last.
func buildForkMessages(history []schema.Message, task string) []schema.Message {
	messages := cloneMessages(history)
	messages = completeToolResults(messages, forkPlaceholder)
	return append(messages, schema.Message{Role: "user", Content: "Complete this fork session's task using the inherited context. Report your result when finished.\n\n" + task})
}
