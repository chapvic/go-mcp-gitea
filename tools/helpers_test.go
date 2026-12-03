package tools

import (
    "errors"
    "fmt"
    "net/http"
    "strings"
    "testing"

    "code.gitea.io/sdk/gitea"

    "go-mcp-gitea/internal/config"
)

func TestEffectiveLimit_Requested(t *testing.T) {
    cfg := config.Default()
    cfg.Behavior.DefaultRepoLimit = 20

    if got := effectiveLimit(5, cfg); got != 5 {
        t.Errorf("effectiveLimit(5) = %d, want 5", got)
    }
    if got := effectiveLimit(100, cfg); got != 100 {
        t.Errorf("effectiveLimit(100) = %d, want 100", got)
    }
}

func TestEffectiveLimit_Fallback(t *testing.T) {
    cfg := config.Default()
    cfg.Behavior.DefaultRepoLimit = 20

    if got := effectiveLimit(0, cfg); got != 20 {
        t.Errorf("effectiveLimit(0) = %d, want 20 (default)", got)
    }
    if got := effectiveLimit(-1, cfg); got != 20 {
        t.Errorf("effectiveLimit(-1) = %d, want 20 (default)", got)
    }
}

func TestClassifyError_Nil(t *testing.T) {
    if got := classifyError(nil, nil); got != nil {
        t.Errorf("classifyError(nil, nil) = %v, want nil", got)
    }
}

func TestClassifyError_PlainError(t *testing.T) {
    base := errors.New("plain error")
    got := classifyError(nil, base)
    if got != base {
        t.Errorf("classifyError should return the original error unchanged, got %v", got)
    }
}

func TestClassifyError_WithStatus(t *testing.T) {
    tests := []struct {
        status  int
        wantMsg string
    }{
        {404, "not found"},
        {403, "permission denied"},
        {409, "conflict"},
        {422, "validation failed"},
    }

    for _, tc := range tests {
        t.Run(fmt.Sprintf("status_%d", tc.status), func(t *testing.T) {
            base := errors.New("api error")
            resp := &gitea.Response{
                Response: &http.Response{StatusCode: tc.status},
            }

            got := classifyError(resp, base)
            if got == nil {
                t.Fatal("classifyError returned nil")
            }
            if !strings.Contains(got.Error(), tc.wantMsg) {
                t.Errorf("classifyError(%d) = %q, want substring %q", tc.status, got.Error(), tc.wantMsg)
            }
        })
    }
}

func TestClassifyError_UnknownStatus(t *testing.T) {
    base := errors.New("api error")
    resp := &gitea.Response{
        Response: &http.Response{StatusCode: 500},
    }

    got := classifyError(resp, base)
    if got != base {
        t.Errorf("unknown status should return original error, got %v", got)
    }
}
