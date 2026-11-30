# DiegoC Agent

**A Go CLI agent harness for exploring cutting-edge agentic AI.**

DiegoC Agent is a command-line AI agent written in Go. It brings together models, tools, context management, and human approval to help you explore code, carry out tasks, and extend agent capabilities from your terminal.

## Features

- **Middleware**: Extend replies, reasoning, model calls, tool execution, and system prompts. The CLI enables context compaction, memory middleware, and loop detection by default. [Middleware interfaces](docs/MIDDLEWARE.md) · [Memory middleware](docs/MEMORY_MIDDLEWARE.md) · [Loop detection](docs/LOOP_DETECTION.md)
- **Context and long-term memory**: Inspect context usage and compact conversations automatically or on demand. Optionally enable long-term memory to extract and retrieve information from past conversations. Memory retrieval requires index services; see the [configuration example](config/config-example.yaml).
- **HITL permission engine**: Check permissions before running tools and request approval in the terminal when needed. The agent can also ask structured questions to clarify requirements.
- **Docker and Kubernetes execution backends**: Run file and command operations in containers or Kubernetes pods using the workspace and execution backend abstractions. See the [workspace backend documentation](docs/WORKSPACE_BACKENDS.md) for configuration and usage.
- **Progressive tool loading and MCP**: Discover built-in and MCP tools on demand. Native Claude and OpenAI tool search protocols are supported, with a compatibility mode for other interfaces. Calls still pass through each tool's permission checks. [MCP configuration example](config/mcp-example.json)
- **Skills**: Provide skill names and descriptions to the model first, then load full instructions on demand to reduce initial context usage.
- **Rewind and Diff**: Rewind conversations and changes made by built-in file tools to a checkpoint, or inspect file changes from each turn. External operations, including Shell and MCP calls, are not reverted.
- **Fork sessions and background agents**: Fork a conversation and switch between sessions. Delegate tasks to background agents, check their status, and send follow-up instructions. [Fork session guide](docs/FORK_SESSION.md)
- **Plan and Execute**: Explore and prepare a plan, then execute it after user confirmation.
- **Scheduled tasks and goal execution**: Use `/loop` to repeat a task at a fixed interval, or `/goal` to check whether a completion condition has been met and continue when necessary.
- **Project instructions and multiple models**: Automatically load `AGENTS.md` from the workspace root. Anthropic- and OpenAI-compatible interfaces are supported; available models depend on the configured service.

## Quick Start

These steps use macOS as an example. You need Go 1.25 or later and Git. Node.js is also required for Node.js-based MCP servers.

```bash
git clone https://github.com/iluv7/DiegoC-Agent.git
cd DiegoC-Agent
git submodule update --init --recursive  # Optional: get Anthropic Skills
cp config/config-example.yaml config/config.yaml
```

Edit `config/config.yaml` and set `provider`, `api_base`, `model`, and `api_key` for your provider. The endpoint and model in the example file are placeholders; update them for your service. Long-term memory is disabled by default and can be enabled with `memory.enabled`. Memory retrieval also requires a working embedding endpoint and ChromaDB.

```bash
make build
./diegoc-agent --workspace /path/to/your/project
```

Without `--workspace`, the agent uses the configured `workspace_dir` (`./workspace` in the example). To connect MCP servers, configure and enable them in `config/mcp.json`; see `config/mcp-example.json` for examples.

The configuration file is searched in this order: `config/config.yaml` in the current directory, `~/.diegoc-agent/config/config.yaml`, and `config/config.yaml` alongside the executable. To launch from other directories, you can copy the configuration to your user directory:

```bash
mkdir -p ~/.diegoc-agent/config
cp config/config.yaml ~/.diegoc-agent/config/config.yaml
```

## Progressive Tool Loading

The CLI supports two modes for built-in and configured MCP tools:

- **Native mode**: Set `native_tool_search: true` in `config/config.yaml`. Anthropic uses Messages API tool search with `defer_loading`; OpenAI uses server-side tool search in the Responses API. The model calls discovered tools directly.
- **Compatibility mode** (default): Find tools with `tool_search` and call them through `tool_invoke`. This supports compatible interfaces that provide ordinary tool calling.

Native mode requires a model and API endpoint that support the corresponding protocol. OpenAI Responses API tool search requires GPT-5.4 or a newer compatible model. `provider: anthropic` selects an interface format; it does not mean every Anthropic-compatible service supports native tool search. Check your provider's support before enabling it.

Both modes aim to keep the request prefix stable during tool discovery, improving the opportunity for cache reuse. Actual cache hits depend on the provider's caching configuration and context changes. Native mode preserves search responses and replays them in later requests. Tool execution still goes through the existing permission checks, and Plan Mode and file rewind rules remain in effect.

## Common Commands

Enter these commands in the interactive interface:

| Command | Description |
| --- | --- |
| `/help` | Show available commands |
| `/context`, `/compact` | Inspect context usage or compact the conversation |
| `/rewind`, `/diff` | Rewind a conversation or files, or inspect file changes |
| `/fork`, `/sessions` | Fork a session, or view and switch sessions |
| `/tasks`, `/send` | View background tasks or send follow-up instructions |
| `/plan`, `/execute` | Prepare a plan and execute it after confirmation |
| `/loop 5m check the build status` | Run a task every five minutes |
| `/goal implement the feature and pass the relevant tests` | Set a goal and check its completion |
| `/clear`, `/exit` | Clear the current session or exit |

`/loop` and `/goal` state is kept in the current process; scheduled tasks require the program to remain running. For details on Rewind, session forking, and other commands, see the [interactive feature guide](docs/CLI_GUIDE.md).

## Development and Testing

```bash
make test
make test TEST_ARGS='./internal/agent'
```

Tests live in `tests/` and are loaded by `make test` using a Go overlay. Running `go test ./...` directly does not load these tests.

## Acknowledgments and License

This project builds on [MiniMax-AI/Mini-Agent](https://github.com/MiniMax-AI/Mini-Agent) and is distributed under the [MIT License](LICENSE).
