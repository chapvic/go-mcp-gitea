package tools

import (
    "fmt"
    "log/slog"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

// effectiveLimit returns the requested limit or the configured default.
func effectiveLimit(requested int, cfg *config.Config) int {
    if requested > 0 {
        return requested
    }
    return cfg.Behavior.DefaultRepoLimit
}

// classifyError wraps an error with a human-readable classification
// based on the Gitea API response status code.
func classifyError(resp *gitea.Response, err error) error {
    if err == nil {
        return nil
    }
    if resp != nil && resp.Response != nil {
        switch resp.StatusCode {
        case 404:
            return fmt.Errorf("not found: %w", err)
        case 403:
            return fmt.Errorf("permission denied: %w", err)
        case 409:
            return fmt.Errorf("conflict: %w", err)
        case 422:
            return fmt.Errorf("validation failed: %w", err)
        }
    }
    return err
}

// registerToolIfEnabled registers a tool if it is enabled in the config.
func registerToolIfEnabled[In, Out any](
    server *mcp.Server,
    cfg *config.Config,
    name string,
    tool *mcp.Tool,
    handler mcp.ToolHandlerFor[In, Out],
) int {
    if !cfg.ToolEnabled(name) {
        return 0
    }
    mcp.AddTool(server, tool, handler)
    return 1
}

// logToolCall logs the tool name and input before invoking the handler.
func logToolCall(name string, input any) {
    slog.Info("tool call", "name", name, "input", fmt.Sprintf("%+v", input))
}
