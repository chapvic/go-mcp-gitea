package config

import (
    "fmt"
    "os"
    "path/filepath"
    "time"

    "github.com/pelletier/go-toml/v2"
)

type Config struct {
    Gitea    GiteaConfig    `toml:"gitea"`
    Behavior BehaviorConfig `toml:"behavior"`
    Server   ServerConfig   `toml:"server"`
    Tools    ToolsConfig    `toml:"tools"`
}

type GiteaConfig struct {
    BaseURL string `toml:"base_url"`
    Token   string `toml:"token"`
}

type BehaviorConfig struct {
    HTTPTimeout      string `toml:"http_timeout"`
    Debug            bool   `toml:"debug"`
    DefaultRepoLimit int    `toml:"default_repo_limit"`
}

type ServerConfig struct {
    CertFile  string `toml:"cert_file"`
    KeyFile   string `toml:"key_file"`
    Insecure  bool   `toml:"insecure"`
    AuthToken string `toml:"auth_token"`
}

type ToolsConfig struct {
    Enabled  []string `toml:"enabled"`
    ReadOnly bool     `toml:"read_only"`
}

var readOnlyTools = map[string]bool{
    "get_my_user_info":          true,
    "get_user_orgs":             true,
    "search_users":              true,
    "get_server_version":        true,
    "list_org_teams":            true,
    "list_repositories":         true,
    "get_dir_content":           true,
    "search_repos":              true,
    "get_file_content":          true,
    "list_branches":             true,
    "list_commits":              true,
    "get_commit":                true,
    "list_issues":               true,
    "get_issue":                 true,
    "list_pull_requests":        true,
    "get_pull_request":          true,
    "get_pull_request_diff":     true,
    "list_pull_request_reviews": true,
    "list_releases":             true,
    "get_release":               true,
    "get_latest_release":        true,
    "list_tags":                 true,
    "get_tag":                   true,
}

func Default() *Config {
    return &Config{
        Gitea: GiteaConfig{
            BaseURL: "https://gitfox.ru",
        },
        Behavior: BehaviorConfig{
            HTTPTimeout:      "30s",
            Debug:            false,
            DefaultRepoLimit: 20,
        },
        Server: ServerConfig{
            CertFile:  "",
            KeyFile:   "",
            Insecure:  false,
            AuthToken: "",
        },
        Tools: ToolsConfig{
            Enabled:  nil,
            ReadOnly: false,
        },
    }
}

func Load(explicitPath string) (*Config, error) {
    cfg := Default()

    path := explicitPath
    if path == "" {
        dir, err := binaryDir()
        if err != nil {
            return nil, fmt.Errorf("cannot determine binary directory: %w", err)
        }
        path = filepath.Join(dir, "go-mcp-gitea.conf")
    }

    if data, err := os.ReadFile(path); err == nil {
        if err := toml.Unmarshal(data, cfg); err != nil {
            return nil, fmt.Errorf("parse %s: %w", path, err)
        }
    }

    if envToken := os.Getenv("GITEA_TOKEN"); envToken != "" {
        cfg.Gitea.Token = envToken
    }
    if envAuth := os.Getenv("MCP_AUTH_TOKEN"); envAuth != "" {
        cfg.Server.AuthToken = envAuth
    }

    return cfg, nil
}

func binaryDir() (string, error) {
    exe, err := os.Executable()
    if err != nil {
        return "", err
    }
    real, err := filepath.EvalSymlinks(exe)
    if err != nil {
        return "", err
    }
    return filepath.Dir(real), nil
}

func (c *Config) Validate() error {
    if c.Gitea.BaseURL == "" {
        return fmt.Errorf("gitea.base_url is required")
    }
    if c.Gitea.Token == "" {
        return fmt.Errorf("Gitea token is required (set GITEA_TOKEN env, -token flag, or gitea.token in config)")
    }
    if _, err := time.ParseDuration(c.Behavior.HTTPTimeout); err != nil {
        return fmt.Errorf("invalid behavior.http_timeout %q: %w", c.Behavior.HTTPTimeout, err)
    }
    if c.Behavior.DefaultRepoLimit <= 0 {
        return fmt.Errorf("behavior.default_repo_limit must be positive")
    }
    if c.Server.CertFile != "" && c.Server.KeyFile == "" {
        return fmt.Errorf("server.cert_file is set but server.key_file is missing")
    }
    if c.Server.KeyFile != "" && c.Server.CertFile == "" {
        return fmt.Errorf("server.key_file is set but server.cert_file is missing")
    }
    return nil
}

// AuthEnabled returns true if HTTP authentication is configured.
func (c *Config) AuthEnabled() bool {
    return c.Server.AuthToken != ""
}

func (c *Config) ToolEnabled(name string) bool {
    if c.Tools.ReadOnly && !readOnlyTools[name] {
        return false
    }
    if len(c.Tools.Enabled) == 0 {
        return true
    }
    for _, t := range c.Tools.Enabled {
        if t == name {
            return true
        }
    }
    return false
}
