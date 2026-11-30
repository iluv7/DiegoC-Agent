package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// RetryConfig holds retry settings.
type RetryConfig struct {
	Enabled         bool    `yaml:"enabled"`
	MaxRetries      int     `yaml:"max_retries"`
	InitialDelay    float64 `yaml:"initial_delay"`
	MaxDelay        float64 `yaml:"max_delay"`
	ExponentialBase float64 `yaml:"exponential_base"`
}

// LLMConfig holds LLM API settings.
type LLMConfig struct {
	NativeToolSearch bool        `yaml:"native_tool_search"`
	APIKey           string      `yaml:"api_key"`
	APIBase          string      `yaml:"api_base"`
	Model            string      `yaml:"model"`
	Provider         string      `yaml:"provider"`
	Retry            RetryConfig `yaml:"retry"`
}

// AgentConfig holds agent settings.
type AgentConfig struct {
	MaxSteps         int    `yaml:"max_steps"`
	WorkspaceDir     string `yaml:"workspace_dir"`
	SystemPromptPath string `yaml:"system_prompt_path"`
	TokenLimit       int    `yaml:"token_limit"` // trigger summarization when exceeded (default 80000)
}

// GoalConfig selects the isolated stop-check model on the same API provider.
type GoalConfig struct {
	Model     string `yaml:"model"`
	MaxChecks int    `yaml:"max_checks"`
}

// DockerWorkspaceConfig configures the container-backed workspace.
type DockerWorkspaceConfig struct {
	Container     string `yaml:"container"`
	Image         string `yaml:"image"`
	RemoveOnClose bool   `yaml:"remove_on_close"`
}

// K8sWorkspaceConfig configures the pod-backed workspace.
type K8sWorkspaceConfig struct {
	Kubeconfig            string `yaml:"kubeconfig"`
	Context               string `yaml:"context"`
	Namespace             string `yaml:"namespace"`
	Pod                   string `yaml:"pod"`
	Container             string `yaml:"container"`
	Image                 string `yaml:"image"`
	Workdir               string `yaml:"workdir"`
	PersistentVolumeClaim string `yaml:"persistent_volume_claim"`
	ImagePullPolicy       string `yaml:"image_pull_policy"`
	RemoveOnClose         bool   `yaml:"remove_on_close"`
	StartTimeoutSeconds   int    `yaml:"start_timeout_seconds"`
}

// WorkspaceConfig selects where tools execute.
type WorkspaceConfig struct {
	// Backend is "local" (host), "docker" (container with the host
	// workspace bind-mounted at the same path) or "k8s" (pod reached
	// through kubectl).
	Backend string                `yaml:"backend"`
	Docker  DockerWorkspaceConfig `yaml:"docker"`
	K8s     K8sWorkspaceConfig    `yaml:"k8s"`
}

// MCPConfig holds MCP timeout settings.
type MCPConfig struct {
	ConnectTimeout float64 `yaml:"connect_timeout"`
	ExecuteTimeout float64 `yaml:"execute_timeout"`
	SSEReadTimeout float64 `yaml:"sse_read_timeout"`
}

// MemoryConfig holds memory pipeline settings.
type MemoryConfig struct {
	InjectionEnabled bool    `yaml:"injection_enabled"`
	Enabled          bool    `yaml:"enabled"`
	WorkingDir       string  `yaml:"working_dir"`
	MaxInputLength   int     `yaml:"max_input_length"`
	CompactRatio     float64 `yaml:"compact_ratio"`
	CompactReserve   int     `yaml:"compact_reserve"`
	ToolResultKeepN  int     `yaml:"tool_result_keep_n"`
	Language         string  `yaml:"language"`
	RetentionDays    int     `yaml:"retention_days"`
	// Phase 9-10: file index + memory_search tool
	ChromaEndpoint string `yaml:"chroma_endpoint"` // ChromaDB HTTP endpoint
	EmbeddingModel string `yaml:"embedding_model"` // embedding API model name
}

// ToolsConfig holds tool feature flags and paths.
type ToolsConfig struct {
	EnableFileTools bool      `yaml:"enable_file_tools"`
	EnableBash      bool      `yaml:"enable_bash"`
	EnableNote      bool      `yaml:"enable_note"`
	EnableSkills    bool      `yaml:"enable_skills"`
	SkillsDir       string    `yaml:"skills_dir"`
	EnableMCP       bool      `yaml:"enable_mcp"`
	MCPConfigPath   string    `yaml:"mcp_config_path"`
	MCP             MCPConfig `yaml:"mcp"`
}

// Config is the root configuration.
type Config struct {
	LLM       LLMConfig       `yaml:"-"`
	Agent     AgentConfig     `yaml:"-"`
	Tools     ToolsConfig     `yaml:"-"`
	Memory    MemoryConfig    `yaml:"-"`
	Goal      GoalConfig      `yaml:"-"`
	Workspace WorkspaceConfig `yaml:"-"`
}

// rawConfig is used to parse YAML with flat and nested keys.
type rawConfig struct {
	NativeToolSearch bool   `yaml:"native_tool_search"`
	APIKey           string `yaml:"api_key"`
	APIBase          string `yaml:"api_base"`
	Model            string `yaml:"model"`
	Provider         string `yaml:"provider"`
	Retry            struct {
		Enabled         bool    `yaml:"enabled"`
		MaxRetries      int     `yaml:"max_retries"`
		InitialDelay    float64 `yaml:"initial_delay"`
		MaxDelay        float64 `yaml:"max_delay"`
		ExponentialBase float64 `yaml:"exponential_base"`
	} `yaml:"retry"`
	MaxSteps         int        `yaml:"max_steps"`
	WorkspaceDir     string     `yaml:"workspace_dir"`
	SystemPromptPath string     `yaml:"system_prompt_path"`
	TokenLimit       int        `yaml:"token_limit"`
	Goal             GoalConfig `yaml:"goal"`
	Workspace        struct {
		Backend string `yaml:"backend"`
		Docker  struct {
			Container     string `yaml:"container"`
			Image         string `yaml:"image"`
			RemoveOnClose bool   `yaml:"remove_on_close"`
		} `yaml:"docker"`
		K8s struct {
			Kubeconfig            string `yaml:"kubeconfig"`
			Context               string `yaml:"context"`
			Namespace             string `yaml:"namespace"`
			Pod                   string `yaml:"pod"`
			Container             string `yaml:"container"`
			Image                 string `yaml:"image"`
			Workdir               string `yaml:"workdir"`
			PersistentVolumeClaim string `yaml:"persistent_volume_claim"`
			ImagePullPolicy       string `yaml:"image_pull_policy"`
			RemoveOnClose         bool   `yaml:"remove_on_close"`
			StartTimeoutSeconds   int    `yaml:"start_timeout_seconds"`
		} `yaml:"k8s"`
	} `yaml:"workspace"`
	Memory           struct {
		InjectionEnabled *bool   `yaml:"injection_enabled"`
		Enabled          bool    `yaml:"enabled"`
		WorkingDir       string  `yaml:"working_dir"`
		MaxInputLength   int     `yaml:"max_input_length"`
		CompactRatio     float64 `yaml:"compact_ratio"`
		CompactReserve   int     `yaml:"compact_reserve"`
		ToolResultKeepN  int     `yaml:"tool_result_keep_n"`
		Language         string  `yaml:"language"`
		RetentionDays    int     `yaml:"retention_days"`
		ChromaEndpoint   string  `yaml:"chroma_endpoint"`
		EmbeddingModel   string  `yaml:"embedding_model"`
	} `yaml:"memory"`
	Tools struct {
		EnableFileTools bool   `yaml:"enable_file_tools"`
		EnableBash      bool   `yaml:"enable_bash"`
		EnableNote      bool   `yaml:"enable_note"`
		EnableSkills    bool   `yaml:"enable_skills"`
		SkillsDir       string `yaml:"skills_dir"`
		EnableMCP       bool   `yaml:"enable_mcp"`
		MCPConfigPath   string `yaml:"mcp_config_path"`
		MCP             struct {
			ConnectTimeout float64 `yaml:"connect_timeout"`
			ExecuteTimeout float64 `yaml:"execute_timeout"`
			SSEReadTimeout float64 `yaml:"sse_read_timeout"`
		} `yaml:"mcp"`
	} `yaml:"tools"`
}

// GetDefaultConfigPath returns the path to config.yaml using priority search.
// 1) ./config/config.yaml (cwd)
// 2) ~/.diegoc-agent/config/config.yaml
// 3) executable dir/config/config.yaml
func GetDefaultConfigPath() string {
	cwd, _ := os.Getwd()
	p1 := filepath.Join(cwd, "config", "config.yaml")
	if pathExists(p1) {
		return p1
	}
	home, _ := os.UserHomeDir()
	p2 := filepath.Join(home, ".diegoc-agent", "config", "config.yaml")
	if pathExists(p2) {
		return p2
	}
	exe, _ := os.Executable()
	exeDir := filepath.Dir(exe)
	p3 := filepath.Join(exeDir, "config", "config.yaml")
	if pathExists(p3) {
		return p3
	}
	return p2
}

// FindConfigFile looks for a file named filename in the same priority order.
func FindConfigFile(filename string) string {
	cwd, _ := os.Getwd()
	p1 := filepath.Join(cwd, "config", filename)
	if pathExists(p1) {
		return p1
	}
	home, _ := os.UserHomeDir()
	p2 := filepath.Join(home, ".diegoc-agent", "config", filename)
	if pathExists(p2) {
		return p2
	}
	exe, _ := os.Executable()
	p3 := filepath.Join(filepath.Dir(exe), "config", filename)
	if pathExists(p3) {
		return p3
	}
	return ""
}

func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// Load reads config from the default path.
func Load() (*Config, error) {
	path := GetDefaultConfigPath()
	return FromYAML(path)
}

// FromYAML reads and validates config from a YAML file.
func FromYAML(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("configuration file not found: %s", path)
		}
		return nil, err
	}
	var raw rawConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid configuration format: %w", err)
	}
	if raw.APIKey == "" || raw.APIKey == "YOUR_API_KEY_HERE" {
		return nil, errors.New("please configure a valid API key in config.yaml")
	}
	// Defaults
	if raw.APIBase == "" {
		raw.APIBase = "https://api.minimax.io"
	}
	if raw.Model == "" {
		raw.Model = "MiniMax-M2.5"
	}
	if raw.Provider == "" {
		raw.Provider = "anthropic"
	}
	if raw.MaxSteps == 0 {
		raw.MaxSteps = 50
	}
	if raw.WorkspaceDir == "" {
		raw.WorkspaceDir = "./workspace"
	}
	if raw.SystemPromptPath == "" {
		raw.SystemPromptPath = "system_prompt.md"
	}
	if raw.TokenLimit <= 0 {
		raw.TokenLimit = 80000
	}
	if raw.Goal.Model == "" {
		raw.Goal.Model = raw.Model
	}
	if raw.Goal.MaxChecks == 0 {
		raw.Goal.MaxChecks = 10
	}
	if raw.Goal.MaxChecks < 1 || raw.Goal.MaxChecks > 100 {
		return nil, fmt.Errorf("goal.max_checks must be between 1 and 100")
	}
	// Workspace backend defaults and validation.
	if raw.Workspace.Backend == "" {
		raw.Workspace.Backend = "local"
	}
	raw.Workspace.Backend = strings.ToLower(raw.Workspace.Backend)
	switch raw.Workspace.Backend {
	case "local", "docker", "k8s":
	default:
		return nil, fmt.Errorf(
			"workspace.backend must be \"local\", \"docker\" or \"k8s\", got %q",
			raw.Workspace.Backend,
		)
	}
	if raw.Workspace.Docker.Container == "" {
		raw.Workspace.Docker.Container = "diegoc-agent-workspace"
	}
	if raw.Workspace.Docker.Image == "" {
		raw.Workspace.Docker.Image = "debian:bookworm-slim"
	}
	if raw.Workspace.K8s.Namespace == "" {
		raw.Workspace.K8s.Namespace = "default"
	}
	if raw.Workspace.K8s.Pod == "" {
		raw.Workspace.K8s.Pod = "diegoc-agent-workspace"
	}
	if raw.Workspace.K8s.Container == "" {
		raw.Workspace.K8s.Container = "agent"
	}
	if raw.Workspace.K8s.Image == "" {
		raw.Workspace.K8s.Image = "debian:bookworm-slim"
	}
	if raw.Workspace.K8s.Workdir == "" {
		raw.Workspace.K8s.Workdir = "/workspace"
	}
	if raw.Workspace.K8s.ImagePullPolicy == "" {
		raw.Workspace.K8s.ImagePullPolicy = "IfNotPresent"
	}
	if raw.Workspace.K8s.StartTimeoutSeconds <= 0 {
		raw.Workspace.K8s.StartTimeoutSeconds = 120
	}
	// Memory defaults
	if raw.Memory.InjectionEnabled == nil {
		enabled := true
		raw.Memory.InjectionEnabled = &enabled
	}
	if raw.Memory.WorkingDir == "" {
		raw.Memory.WorkingDir = ".reme"
	}
	if raw.Memory.MaxInputLength <= 0 {
		raw.Memory.MaxInputLength = 128000
	}
	if raw.Memory.CompactRatio <= 0 {
		raw.Memory.CompactRatio = 0.7
	}
	if raw.Memory.CompactReserve <= 0 {
		raw.Memory.CompactReserve = 10000
	}
	if raw.Memory.ToolResultKeepN <= 0 {
		raw.Memory.ToolResultKeepN = 3
	}
	if raw.Memory.Language == "" {
		raw.Memory.Language = "zh"
	}
	if raw.Memory.RetentionDays <= 0 {
		raw.Memory.RetentionDays = 3
	}
	if raw.Memory.ChromaEndpoint == "" {
		raw.Memory.ChromaEndpoint = "http://localhost:8000"
	}
	if raw.Memory.EmbeddingModel == "" {
		raw.Memory.EmbeddingModel = "text-embedding-v4"
	}
	if raw.Retry.InitialDelay == 0 {
		raw.Retry.InitialDelay = 1.0
	}
	if raw.Retry.MaxDelay == 0 {
		raw.Retry.MaxDelay = 60.0
	}
	if raw.Retry.ExponentialBase == 0 {
		raw.Retry.ExponentialBase = 2.0
	}
	if raw.Tools.SkillsDir == "" {
		raw.Tools.SkillsDir = "./skills"
	}
	if raw.Tools.MCPConfigPath == "" {
		raw.Tools.MCPConfigPath = "mcp.json"
	}
	if raw.Tools.MCP.ConnectTimeout == 0 {
		raw.Tools.MCP.ConnectTimeout = 10.0
	}
	if raw.Tools.MCP.ExecuteTimeout == 0 {
		raw.Tools.MCP.ExecuteTimeout = 60.0
	}
	if raw.Tools.MCP.SSEReadTimeout == 0 {
		raw.Tools.MCP.SSEReadTimeout = 120.0
	}
	if raw.Retry.MaxRetries == 0 {
		raw.Retry.MaxRetries = 3
	}

	cfg := &Config{
		Goal: raw.Goal,
		LLM: LLMConfig{
			NativeToolSearch: raw.NativeToolSearch,
			APIKey:           raw.APIKey,
			APIBase:          raw.APIBase,
			Model:            raw.Model,
			Provider:         raw.Provider,
			Retry: RetryConfig{
				Enabled:         raw.Retry.Enabled,
				MaxRetries:      raw.Retry.MaxRetries,
				InitialDelay:    raw.Retry.InitialDelay,
				MaxDelay:        raw.Retry.MaxDelay,
				ExponentialBase: raw.Retry.ExponentialBase,
			},
		},
		Agent: AgentConfig{
			MaxSteps:         raw.MaxSteps,
			WorkspaceDir:     raw.WorkspaceDir,
			SystemPromptPath: raw.SystemPromptPath,
			TokenLimit:       raw.TokenLimit,
		},
		Tools: ToolsConfig{
			EnableFileTools: raw.Tools.EnableFileTools,
			EnableBash:      raw.Tools.EnableBash,
			EnableNote:      raw.Tools.EnableNote,
			EnableSkills:    raw.Tools.EnableSkills,
			SkillsDir:       raw.Tools.SkillsDir,
			EnableMCP:       raw.Tools.EnableMCP,
			MCPConfigPath:   raw.Tools.MCPConfigPath,
			MCP: MCPConfig{
				ConnectTimeout: raw.Tools.MCP.ConnectTimeout,
				ExecuteTimeout: raw.Tools.MCP.ExecuteTimeout,
				SSEReadTimeout: raw.Tools.MCP.SSEReadTimeout,
			},
		},
		Memory: MemoryConfig{
			InjectionEnabled: *raw.Memory.InjectionEnabled,
			Enabled:          raw.Memory.Enabled,
			WorkingDir:       raw.Memory.WorkingDir,
			MaxInputLength:   raw.Memory.MaxInputLength,
			CompactRatio:     raw.Memory.CompactRatio,
			CompactReserve:   raw.Memory.CompactReserve,
			ToolResultKeepN:  raw.Memory.ToolResultKeepN,
			Language:         raw.Memory.Language,
			RetentionDays:    raw.Memory.RetentionDays,
			ChromaEndpoint:   raw.Memory.ChromaEndpoint,
			EmbeddingModel:   raw.Memory.EmbeddingModel,
		},
		Workspace: WorkspaceConfig{
			Backend: raw.Workspace.Backend,
			Docker: DockerWorkspaceConfig{
				Container:     raw.Workspace.Docker.Container,
				Image:         raw.Workspace.Docker.Image,
				RemoveOnClose: raw.Workspace.Docker.RemoveOnClose,
			},
			K8s: K8sWorkspaceConfig{
				Kubeconfig:            raw.Workspace.K8s.Kubeconfig,
				Context:               raw.Workspace.K8s.Context,
				Namespace:             raw.Workspace.K8s.Namespace,
				Pod:                   raw.Workspace.K8s.Pod,
				Container:             raw.Workspace.K8s.Container,
				Image:                 raw.Workspace.K8s.Image,
				Workdir:               raw.Workspace.K8s.Workdir,
				PersistentVolumeClaim: raw.Workspace.K8s.PersistentVolumeClaim,
				ImagePullPolicy:       raw.Workspace.K8s.ImagePullPolicy,
				RemoveOnClose:         raw.Workspace.K8s.RemoveOnClose,
				StartTimeoutSeconds:   raw.Workspace.K8s.StartTimeoutSeconds,
			},
		},
	}
	return cfg, nil
}
