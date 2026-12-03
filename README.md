# go-mcp-gitea

MCP (Model Context Protocol) server for Gitea, written in Go. Exposes 42 tools
for working with repositories, files, branches, commits, issues, pull requests,
releases, tags, organizations, Actions secrets/variables, and service metadata.

## Features

- **Transports:** `stdio` (default), Streamable HTTP (`/mcp`), legacy SSE (`/`).
- **HTTPS:** enabled with `-cert` and `-key` (or `[server]` config).
- **HTTP auth:** optional Bearer token via `auth_token` / `MCP_AUTH_TOKEN` / `-auth-token`.
- **Tool filtering:** empty `[tools] enabled` list means "all tools enabled"; `read_only = true` disables write tools.
- **Logging:** structured `slog` output to stderr, including tool calls and request timings.

## Build

Requires Go 1.25+.

```bash
make build          # builds ./go-mcp-gitea with version from VERSION
make clean          # removes the binary
make run-http       # builds and runs in HTTP mode on 127.0.0.1:8000
```

## Docker

```bash
docker build -t go-mcp-gitea .
docker run -d --name go-mcp-gitea \
  -p 8000:8000 \
  -v $(pwd)/go-mcp-gitea.conf:/app/go-mcp-gitea.conf:ro \
  go-mcp-gitea \
  server -all
```

The container listens on `0.0.0.0:8000` and serves `/mcp` (Streamable HTTP) or
`/` (SSE, when `-sse` is passed). Mount the config read-only; `GITEA_TOKEN` and
`MCP_AUTH_TOKEN` can be passed with `-e`:

```bash
docker run -d --name go-mcp-gitea \
  -p 8000:8000 \
  -e GITEA_TOKEN="..." \
  -e MCP_AUTH_TOKEN="..." \
  go-mcp-gitea \
  server -all
```

## Configuration

Copy `go-mcp-gitea.conf.example` to `go-mcp-gitea.conf` next to the binary and fill in the values.

```toml
[gitea]
base_url = "https://my.gitea.tld"
token = ""            # leave empty and use GITEA_TOKEN env instead

[behavior]
http_timeout = "30s"
debug = false
default_repo_limit = 20

[server]
# cert_file = "/path/to/cert.pem"
# key_file = "/path/to/key.pem"
# insecure = false
# auth_token = ""     # empty = no auth; set to require Bearer token

[tools]
read_only = false     # true = only read-only tools
enabled = []          # empty = all tools enabled
```

**Priority:** CLI flags > env > config file > built-in defaults.
For tokens, env wins over config file.

**Config location:** `go-mcp-gitea.conf` next to the binary. Use `-c <path>` to override.

## Running

### stdio (MCP clients on the same machine)

```bash
./go-mcp-gitea
```

The MCP client launches this process and communicates over stdin/stdout. Manual
launch from a terminal prints usage and exits.

### Streamable HTTP (modern clients)

```bash
./go-mcp-gitea server -p 8000
./go-mcp-gitea server -p 8000 -all
./go-mcp-gitea server -p 8443 -all -cert cert.pem -key key.pem
./go-mcp-gitea server -p 8000 -all -auth-token "my-secret"
```

Endpoint: `http://<host>:<port>/mcp`.

### SSE (legacy clients)

```bash
./go-mcp-gitea server -p 8000 -all -sse
./go-mcp-gitea server -p 8000 -all -sse -auth-token "my-secret"
```

Endpoint: `http://<host>:<port>/`.

Press Ctrl-C to stop the server gracefully.

## HTTP Authentication

If `auth_token` is set (in config, `MCP_AUTH_TOKEN` env, or `-auth-token` flag),
all HTTP/SSE requests must include:

```
Authorization: Bearer <auth_token>
```

Requests without it receive `401 Unauthorized`. In LM Studio / Bionic, add this
header under **Request headers**:

- Name: `Authorization`
- Value: `Bearer <auth_token>`

If `auth_token` is empty (default), authentication is disabled.

## Connecting from LM Studio / Bionic

### stdio

Copy `mcp.json.example` into your client's config and set the absolute path:

```json
{
  "mcpServers": {
    "go-mcp-gitea": {
      "command": "/absolute/path/to/go-mcp-gitea",
      "env": { "GITEA_TOKEN": "your_token_here" }
    }
  }
}
```

#### Windows path

On Windows, use escaped backslashes or forward slashes:

```json
{
  "mcpServers": {
    "go-mcp-gitea": {
      "command": "C:\\Users\\user\\go-mcp-gitea\\go-mcp-gitea.exe",
      "env": { "GITEA_TOKEN": "your_token_here" }
    }
  }
}
```

Forward slashes also work: `C:/Users/user/go-mcp-gitea/go-mcp-gitea.exe`.

### Streamable HTTP

```json
{
  "mcpServers": {
    "go-mcp-gitea": {
      "url": "http://<vm-address>:8000/mcp",
      "headers": { "Authorization": "Bearer <auth_token>" }
    }
  }
}
```

If `auth_token` is empty, the `headers` field can be omitted.

### SSE (legacy)

```json
{
  "mcpServers": {
    "go-mcp-gitea": {
      "url": "http://<vm-address>:8000/",
      "headers": { "Authorization": "Bearer <auth_token>" }
    }
  }
}
```

## Available tools

42 tools, grouped by category:

**Users & auth:** `get_my_user_info`, `get_user_orgs`, `search_users`

**Repositories:** `list_repositories`, `get_dir_content`, `search_repos`, `create_repo`, `fork_repo`

**Branches:** `list_branches`, `create_branch`, `delete_branch`

**Files:** `get_file_content`, `create_or_update_file`, `delete_file`

**Commits:** `list_commits`, `get_commit`

**Issues:** `list_issues`, `get_issue`, `create_issue`, `create_issue_comment`, `edit_issue`, `edit_issue_comment`

**Pull requests:** `list_pull_requests`, `get_pull_request`, `create_pull_request`, `get_pull_request_diff`, `merge_pull_request`, `list_pull_request_reviews`, `create_pull_request_review`

**Releases:** `list_releases`, `create_release`, `get_release`, `get_latest_release`, `delete_release`

**Tags:** `list_tags`, `create_tag`, `delete_tag`, `get_tag`

**Organizations:** `list_org_teams`

**Actions:** `create_repo_action_secret`, `create_repo_action_variable`

**Service metadata:** `get_server_version`

## Logging

The server logs to stderr with `slog`:

- `tools registered count=N` at startup;
- `server listening transport=... addr=... auth=...` at startup;
- `client request method=... status=... duration_ms=...` per HTTP request;
- `auth failed remote_addr=...` on 401;
- `tool call name=... input=...` per tool invocation.

Set `debug = true` in `[behavior]` or pass `-debug` for more verbose output.

## Testing

```bash
go test ./internal/config/ -v     # config: priority, read_only, auth, defaults
go test ./tools/ -v               # tools: effectiveLimit, classifyError
```

## Known limitations

- Tools without a method in Gitea SDK v0.21.0 use direct HTTP:
  `fork_repo`, `get_tag`.
- Actions: only `create_repo_action_secret` and `create_repo_action_variable`
  are implemented. Listing workflows, runs, jobs, logs, secrets, and variables
  is not available in the SDK.
- Organization labels (`list_org_labels`, `create_org_label`, etc.) are not
  implemented.
- SSE transport is legacy; prefer Streamable HTTP when possible.

## License

MIT. Copyright (c) 2026, Chapvic.
