package config

import (
    "os"
    "path/filepath"
    "testing"
)

func TestDefault(t *testing.T) {
    cfg := Default()

    if cfg.Gitea.BaseURL != "https://gitfox.ru" {
        t.Errorf("BaseURL = %q, want %q", cfg.Gitea.BaseURL, "https://gitfox.ru")
    }
    if cfg.Behavior.HTTPTimeout != "30s" {
        t.Errorf("HTTPTimeout = %q, want %q", cfg.Behavior.HTTPTimeout, "30s")
    }
    if cfg.Behavior.DefaultRepoLimit != 20 {
        t.Errorf("DefaultRepoLimit = %d, want 20", cfg.Behavior.DefaultRepoLimit)
    }
    if len(cfg.Tools.Enabled) != 0 {
        t.Errorf("Enabled = %v, want empty (all tools)", cfg.Tools.Enabled)
    }
    if cfg.Tools.ReadOnly {
        t.Error("ReadOnly = true, want false by default")
    }
    if cfg.AuthEnabled() {
        t.Error("AuthEnabled() = true, want false by default")
    }
}

func TestAuthEnabled(t *testing.T) {
    cfg := Default()
    if cfg.AuthEnabled() {
        t.Error("AuthEnabled() = true with empty token")
    }
    cfg.Server.AuthToken = "secret"
    if !cfg.AuthEnabled() {
        t.Error("AuthEnabled() = false with non-empty token")
    }
}

func TestLoad_EnvOverridesAuthToken(t *testing.T) {
    dir := t.TempDir()
    path := filepath.Join(dir, "go-mcp-gitea.conf")
    content := `
[gitea]
base_url = "https://example.com"
token = "config-token"

[server]
auth_token = "config-auth"
`
    if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
        t.Fatal(err)
    }

    t.Setenv("MCP_AUTH_TOKEN", "env-auth")

    cfg, err := Load(path)
    if err != nil {
        t.Fatalf("Load error: %v", err)
    }
    if cfg.Server.AuthToken != "env-auth" {
        t.Errorf("auth_token = %q, want %q (env should win)", cfg.Server.AuthToken, "env-auth")
    }
}

func TestLoad_AuthTokenFromConfig(t *testing.T) {
    dir := t.TempDir()
    path := filepath.Join(dir, "go-mcp-gitea.conf")
    content := `
[gitea]
base_url = "https://example.com"
token = "config-token"

[server]
auth_token = "config-auth"
`
    if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
        t.Fatal(err)
    }

    // Ensure env does not interfere.
    t.Setenv("MCP_AUTH_TOKEN", "")

    cfg, err := Load(path)
    if err != nil {
        t.Fatalf("Load error: %v", err)
    }
    if cfg.Server.AuthToken != "config-auth" {
        t.Errorf("auth_token = %q, want %q", cfg.Server.AuthToken, "config-auth")
    }
}

func TestToolEnabled_EmptyMeansAll(t *testing.T) {
    cfg := Default()
    if !cfg.ToolEnabled("anything") {
        t.Error("empty Enabled list should enable any tool")
    }
}

func TestToolEnabled_ExplicitList(t *testing.T) {
    cfg := Default()
    cfg.Tools.Enabled = []string{"list_repositories", "get_file_content"}

    if !cfg.ToolEnabled("list_repositories") {
        t.Error("list_repositories should be enabled")
    }
    if cfg.ToolEnabled("delete_file") {
        t.Error("delete_file should NOT be enabled")
    }
}

func TestToolEnabled_ReadOnlyAllowsReadOnly(t *testing.T) {
    cfg := Default()
    cfg.Tools.ReadOnly = true

    for _, name := range []string{"list_repositories", "get_file_content", "get_tag"} {
        if !cfg.ToolEnabled(name) {
            t.Errorf("read-only mode should enable %q", name)
        }
    }
}

func TestToolEnabled_ReadOnlyBlocksWrites(t *testing.T) {
    cfg := Default()
    cfg.Tools.ReadOnly = true

    for _, name := range []string{"create_repo", "delete_file", "create_tag", "merge_pull_request"} {
        if cfg.ToolEnabled(name) {
            t.Errorf("read-only mode should NOT enable %q", name)
        }
    }
}

func TestToolEnabled_ReadOnlyOverridesExplicitList(t *testing.T) {
    cfg := Default()
    cfg.Tools.ReadOnly = true
    cfg.Tools.Enabled = []string{"list_repositories", "create_repo"}

    if !cfg.ToolEnabled("list_repositories") {
        t.Error("list_repositories should be enabled")
    }
    if cfg.ToolEnabled("create_repo") {
        t.Error("create_repo should NOT be enabled (read-only mode)")
    }
}

func TestValidate_RequiresToken(t *testing.T) {
    cfg := Default()
    if err := cfg.Validate(); err == nil {
        t.Error("expected error when token is empty")
    }
}

func TestValidate_ValidConfig(t *testing.T) {
    cfg := Default()
    cfg.Gitea.Token = "test-token"
    if err := cfg.Validate(); err != nil {
        t.Errorf("unexpected error: %v", err)
    }
}

func TestValidate_CertWithoutKey(t *testing.T) {
    cfg := Default()
    cfg.Gitea.Token = "test-token"
    cfg.Server.CertFile = "/path/to/cert.pem"
    if err := cfg.Validate(); err == nil {
        t.Error("expected error")
    }
}

func TestValidate_KeyWithoutCert(t *testing.T) {
    cfg := Default()
    cfg.Gitea.Token = "test-token"
    cfg.Server.KeyFile = "/path/to/key.pem"
    if err := cfg.Validate(); err == nil {
        t.Error("expected error")
    }
}

func TestLoad_EnvOverridesConfigToken(t *testing.T) {
    dir := t.TempDir()
    path := filepath.Join(dir, "go-mcp-gitea.conf")
    content := `
[gitea]
base_url = "https://example.com"
token = "config-token"
`
    if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
        t.Fatal(err)
    }
    t.Setenv("GITEA_TOKEN", "env-token")

    cfg, err := Load(path)
    if err != nil {
        t.Fatalf("Load error: %v", err)
    }
    if cfg.Gitea.Token != "env-token" {
        t.Errorf("token = %q, want env-token", cfg.Gitea.Token)
    }
}

func TestLoad_NoFileUsesDefaults(t *testing.T) {
    dir := t.TempDir()
    path := filepath.Join(dir, "nonexistent.conf")

    cfg, err := Load(path)
    if err != nil {
        t.Fatalf("Load error: %v", err)
    }
    if cfg.Gitea.BaseURL != "https://gitfox.ru" {
        t.Errorf("BaseURL = %q, want default", cfg.Gitea.BaseURL)
    }
}
