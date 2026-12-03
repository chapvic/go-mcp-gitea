package main

import (
    "context"
    "crypto/subtle"
    "crypto/tls"
    "fmt"
    "log/slog"
    "net/http"
    "os"
    "time"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/tools"
)

func setupMCPServer(cfg *Config, version string) (*mcp.Server, error) {
    timeout, err := time.ParseDuration(cfg.Behavior.HTTPTimeout)
    if err != nil {
        return nil, err
    }

    httpClient := &http.Client{Timeout: timeout}

    opts := []gitea.ClientOption{
        gitea.SetToken(cfg.Gitea.Token),
        gitea.SetHTTPClient(httpClient),
    }
    if cfg.Behavior.Debug {
        opts = append(opts, gitea.SetDebugMode())
    }

    giteaClient, err := gitea.NewClient(cfg.Gitea.BaseURL, opts...)
    if err != nil {
        return nil, fmt.Errorf("create gitea client: %w", err)
    }

    logLevel := slog.LevelInfo
    if cfg.Behavior.Debug {
        logLevel = slog.LevelDebug
    }
    logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
        Level: logLevel,
    }))

    server := mcp.NewServer(&mcp.Implementation{
        Name:    "go-mcp-gitea",
        Version: version,
    }, &mcp.ServerOptions{
        Logger: logger,
    })

    total := 0
    total += tools.RegisterRepositoryTools(server, giteaClient, cfg)
    total += tools.RegisterFileTools(server, giteaClient, cfg)
    total += tools.RegisterBranchTools(server, giteaClient, cfg)
    total += tools.RegisterCommitTools(server, giteaClient, cfg)
    total += tools.RegisterIssueTools(server, giteaClient, cfg)
    total += tools.RegisterPullTools(server, giteaClient, cfg)
    total += tools.RegisterReleaseTools(server, giteaClient, cfg)
    total += tools.RegisterUserTools(server, giteaClient, cfg)
    total += tools.RegisterActionTools(server, giteaClient, cfg)

    slog.Info("tools registered", "count", total)

    return server, nil
}

type responseWriter struct {
    http.ResponseWriter
    status int
    bytes  int
}

func (w *responseWriter) WriteHeader(status int) {
    w.status = status
    w.ResponseWriter.WriteHeader(status)
}

func (w *responseWriter) Write(b []byte) (int, error) {
    n, err := w.ResponseWriter.Write(b)
    w.bytes += n
    return n, err
}

func logMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet && r.Method != http.MethodPost {
            next.ServeHTTP(w, r)
            return
        }

        start := time.Now()
        rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
        next.ServeHTTP(rw, r)
        duration := time.Since(start)

        slog.Info("client request",
            "method", r.Method,
            "path", r.URL.Path,
            "remote_addr", r.RemoteAddr,
            "user_agent", r.UserAgent(),
            "status", rw.status,
            "bytes", rw.bytes,
            "duration_ms", duration.Milliseconds(),
        )
    })
}

// authMiddleware requires a Bearer token if cfg.AuthEnabled().
func authMiddleware(cfg *Config, next http.Handler) http.Handler {
    if !cfg.AuthEnabled() {
        return next
    }
    expected := []byte("Bearer " + cfg.Server.AuthToken)
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        got := []byte(r.Header.Get("Authorization"))
        if subtle.ConstantTimeCompare(got, expected) != 1 {
            w.Header().Set("WWW-Authenticate", `Bearer realm="go-mcp-gitea"`)
            http.Error(w, "unauthorized", http.StatusUnauthorized)
            slog.Warn("auth failed", "remote_addr", r.RemoteAddr, "path", r.URL.Path)
            return
        }
        next.ServeHTTP(w, r)
    })
}

func wrapHandler(cfg *Config, handler http.Handler) http.Handler {
    return logMiddleware(authMiddleware(cfg, handler))
}

func RunServer(cfg *Config, version string) error {
    server, err := setupMCPServer(cfg, version)
    if err != nil {
        return err
    }

    slog.Info("server starting", "transport", "stdio")
    return server.Run(context.Background(), &mcp.StdioTransport{})
}

func RunHTTPServer(ctx context.Context, cfg *Config, version string, port int, listenAll bool) error {
    server, err := setupMCPServer(cfg, version)
    if err != nil {
        return err
    }

    handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
        return server
    }, &mcp.StreamableHTTPOptions{
        DisableLocalhostProtection: cfg.Server.Insecure,
    })

    wrapped := wrapHandler(cfg, handler)

    host := "127.0.0.1"
    if listenAll {
        host = "0.0.0.0"
    }
    addr := fmt.Sprintf("%s:%d", host, port)

    httpServer := &http.Server{
        Addr:    addr,
        Handler: wrapped,
    }

    useTLS := cfg.Server.CertFile != "" && cfg.Server.KeyFile != ""
    if useTLS {
        httpServer.TLSConfig = &tls.Config{
            MinVersion: tls.VersionTLS12,
        }
    }

    go func() {
        <-ctx.Done()
        shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        httpServer.Shutdown(shutdownCtx)
    }()

    scheme := "http"
    if useTLS {
        scheme = "https"
    }

    scope := "localhost only"
    if listenAll {
        scope = "all interfaces"
    }

    protection := "enabled"
    if cfg.Server.Insecure {
        protection = "disabled"
    }

    authStatus := "disabled"
    if cfg.AuthEnabled() {
        authStatus = "enabled"
    }

    slog.Info("server listening",
        "transport", "streamable-http",
        "scheme", scheme,
        "addr", addr,
        "scope", scope,
        "protection", protection,
        "auth", authStatus,
    )

    var serveErr error
    if useTLS {
        serveErr = httpServer.ListenAndServeTLS(cfg.Server.CertFile, cfg.Server.KeyFile)
    } else {
        serveErr = httpServer.ListenAndServe()
    }

    if serveErr != nil && serveErr != http.ErrServerClosed {
        return serveErr
    }

    slog.Info("server stopped")
    return nil
}

func RunSSEServer(ctx context.Context, cfg *Config, version string, port int, listenAll bool) error {
    server, err := setupMCPServer(cfg, version)
    if err != nil {
        return err
    }

    handler := mcp.NewSSEHandler(func(req *http.Request) *mcp.Server {
        return server
    }, nil)

    wrapped := wrapHandler(cfg, handler)

    host := "127.0.0.1"
    if listenAll {
        host = "0.0.0.0"
    }
    addr := fmt.Sprintf("%s:%d", host, port)

    httpServer := &http.Server{
        Addr:    addr,
        Handler: wrapped,
    }

    useTLS := cfg.Server.CertFile != "" && cfg.Server.KeyFile != ""
    if useTLS {
        httpServer.TLSConfig = &tls.Config{
            MinVersion: tls.VersionTLS12,
        }
    }

    go func() {
        <-ctx.Done()
        shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        httpServer.Shutdown(shutdownCtx)
    }()

    scheme := "http"
    if useTLS {
        scheme = "https"
    }

    scope := "localhost only"
    if listenAll {
        scope = "all interfaces"
    }

    authStatus := "disabled"
    if cfg.AuthEnabled() {
        authStatus = "enabled"
    }

    slog.Info("server listening",
        "transport", "sse",
        "scheme", scheme,
        "addr", addr,
        "scope", scope,
        "auth", authStatus,
    )

    var serveErr error
    if useTLS {
        serveErr = httpServer.ListenAndServeTLS(cfg.Server.CertFile, cfg.Server.KeyFile)
    } else {
        serveErr = httpServer.ListenAndServe()
    }

    if serveErr != nil && serveErr != http.ErrServerClosed {
        return serveErr
    }

    slog.Info("server stopped")
    return nil
}
