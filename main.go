package main

import (
    "context"
    "flag"
    "fmt"
    "os"
    "os/signal"
    "syscall"

    "golang.org/x/term"
)

var Version = "dev"

const (
    bannerCopyright = "Copyright (c) 2026, Chapvic (MIT License)"
    bannerName      = "Gitea MCP Server"
)

func printBanner() {
    fmt.Fprintf(os.Stderr, "%s, v%s\n", bannerName, Version)
    fmt.Fprintln(os.Stderr, bannerCopyright)
    fmt.Fprintln(os.Stderr)
}

func main() {
    printBanner()

    if len(os.Args) < 2 {
        if term.IsTerminal(int(os.Stdin.Fd())) {
            fmt.Fprintln(os.Stderr, "go-mcp-gitea is an MCP server and is meant to be launched by an MCP client")
            fmt.Fprintln(os.Stderr, "(LM Studio, Bionic, etc.), not from an interactive terminal.")
            fmt.Fprintln(os.Stderr)
            printUsage()
            os.Exit(0)
        }
        runStdioMode("")
        return
    }

    subcommand := os.Args[1]
    args := os.Args[2:]

    switch subcommand {
    case "server":
        runServerMode(args)
    case "-version", "--version":
        fmt.Println(Version)
        os.Exit(0)
    case "-h", "--help":
        printUsage()
        os.Exit(0)
    default:
        fmt.Fprintf(os.Stderr, "unknown command: %s\n", subcommand)
        printUsage()
        os.Exit(1)
    }
}

func runStdioMode(configPath string) {
    cfg, err := LoadConfig(configPath)
    if err != nil {
        fmt.Fprintf(os.Stderr, "config error: %v\n", err)
        os.Exit(1)
    }

    if err := cfg.Validate(); err != nil {
        fmt.Fprintf(os.Stderr, "invalid config: %v\n", err)
        os.Exit(1)
    }

    if err := RunServer(cfg, Version); err != nil {
        fmt.Fprintf(os.Stderr, "server error: %v\n", err)
        os.Exit(1)
    }
}

func runServerMode(args []string) {
    fs := flag.NewFlagSet("server", flag.ExitOnError)
    configPath := fs.String("c", "", "path to config file (default: <binary_dir>/go-mcp-gitea.conf)")
    token := fs.String("token", "", "Gitea access token (overrides config and GITEA_TOKEN)")
    debug := fs.Bool("debug", false, "enable debug output")
    port := fs.Int("p", 8000, "HTTP port to listen on")
    listenAll := fs.Bool("all", false, "listen on all interfaces (0.0.0.0) instead of localhost")
    sseMode := fs.Bool("sse", false, "use legacy SSE transport instead of Streamable HTTP")
    certFlag := fs.String("cert", "", "path to TLS certificate file (enables HTTPS)")
    keyFlag := fs.String("key", "", "path to TLS private key file (enables HTTPS)")
    insecureFlag := fs.Bool("insecure", false, "disable localhost protection (debugging only)")
    authTokenFlag := fs.String("auth-token", "", "require this Bearer token for HTTP/SSE requests (overrides config and MCP_AUTH_TOKEN)")

    fs.Parse(args)

    cfg, err := LoadConfig(*configPath)
    if err != nil {
        fmt.Fprintf(os.Stderr, "config error: %v\n", err)
        os.Exit(1)
    }

    fs.Visit(func(f *flag.Flag) {
        switch f.Name {
        case "token":
            cfg.Gitea.Token = *token
        case "debug":
            cfg.Behavior.Debug = *debug
        case "cert":
            cfg.Server.CertFile = *certFlag
        case "key":
            cfg.Server.KeyFile = *keyFlag
        case "insecure":
            cfg.Server.Insecure = *insecureFlag
        case "auth-token":
            cfg.Server.AuthToken = *authTokenFlag
        }
    })

    if err := cfg.Validate(); err != nil {
        fmt.Fprintf(os.Stderr, "invalid config: %v\n", err)
        os.Exit(1)
    }

    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    if *sseMode {
        if err := RunSSEServer(ctx, cfg, Version, *port, *listenAll); err != nil {
            fmt.Fprintf(os.Stderr, "sse server error: %v\n", err)
            os.Exit(1)
        }
    } else {
        if err := RunHTTPServer(ctx, cfg, Version, *port, *listenAll); err != nil {
            fmt.Fprintf(os.Stderr, "http server error: %v\n", err)
            os.Exit(1)
        }
    }
}

func printUsage() {
    fmt.Fprintf(os.Stderr, `go-mcp-gitea %s — MCP server for Gitea

Usage:
  go-mcp-gitea                     Start MCP server in stdio mode (for MCP clients)
  go-mcp-gitea server [-p 8000]    Start MCP server over HTTP (listens on localhost)
  go-mcp-gitea -version            Print version and exit
  go-mcp-gitea -h                  Show this help

Flags for "server" subcommand:
  -p int          HTTP port to listen on (default 8000)
  -all            Listen on all interfaces (0.0.0.0) instead of localhost
  -sse            Use legacy SSE transport (for older clients)
  -cert string    Path to TLS certificate file (enables HTTPS)
  -key string     Path to TLS private key file (enables HTTPS)
  -insecure       Disable localhost protection (debugging only)
  -auth-token str Require this Bearer token for HTTP/SSE requests
  -c string       Path to config file
  -token string   Gitea access token
  -debug          Enable debug output

Config:
  By default, go-mcp-gitea.conf is looked up next to the binary.
  The [server] section can provide cert_file, key_file, insecure, auth_token.
  CLI flags override config values.
`, Version)
}
