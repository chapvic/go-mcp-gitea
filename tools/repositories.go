package tools

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

type ListReposInput struct {
    Limit int `json:"limit,omitempty" jsonschema:"maximum number of repositories to return (default: from config)"`
}

type ListReposOutput struct {
    Repositories []RepoInfo `json:"repositories"`
}

type RepoInfo struct {
    FullName string `json:"full_name"`
    HTMLURL  string `json:"html_url"`
    Private  bool   `json:"private"`
}

type GetDirContentInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Path  string `json:"path,omitempty" jsonschema:"directory path inside the repository (default: root)"`
    Ref   string `json:"ref,omitempty" jsonschema:"branch or commit (default: default branch)"`
}

type DirEntry struct {
    Name string `json:"name"`
    Path string `json:"path"`
    Type string `json:"type"`
    Size int64  `json:"size,omitempty"`
    SHA  string `json:"sha"`
}

type GetDirContentOutput struct {
    Entries []DirEntry `json:"entries"`
}

type SearchReposInput struct {
    Query string `json:"query" jsonschema:"search query"`
    Limit int    `json:"limit,omitempty" jsonschema:"maximum number of repositories to return"`
}

type SearchReposOutput struct {
    Repositories []RepoInfo `json:"repositories"`
}

type CreateRepoInput struct {
    Name        string `json:"name" jsonschema:"repository name"`
    Description string `json:"description,omitempty" jsonschema:"repository description"`
    Private     bool   `json:"private,omitempty" jsonschema:"whether the repository is private"`
    AutoInit    bool   `json:"auto_init,omitempty" jsonschema:"initialize the repository with a README"`
}

type CreateRepoOutput struct {
    FullName string `json:"full_name"`
    HTMLURL  string `json:"html_url"`
}

type ForkRepoInput struct {
    Owner    string `json:"owner" jsonschema:"owner of the source repository"`
    Repo     string `json:"repo" jsonschema:"name of the source repository"`
    NewOwner string `json:"new_owner,omitempty" jsonschema:"target owner (default: current user)"`
}

type ForkRepoOutput struct {
    FullName string `json:"full_name"`
    HTMLURL  string `json:"html_url"`
}

func RegisterRepositoryTools(server *mcp.Server, client *gitea.Client, cfg *config.Config) int {
    count := 0

    count += registerToolIfEnabled(server, cfg, "list_repositories",
        &mcp.Tool{
            Name:        "list_repositories",
            Description: "List repositories for the authenticated Gitea user",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ListReposInput) (*mcp.CallToolResult, ListReposOutput, error) {
            logToolCall("list_repositories", input)
            return handleListRepositories(ctx, client, cfg, input)
        })

    count += registerToolIfEnabled(server, cfg, "get_dir_content",
        &mcp.Tool{
            Name:        "get_dir_content",
            Description: "List contents of a directory in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetDirContentInput) (*mcp.CallToolResult, GetDirContentOutput, error) {
            logToolCall("get_dir_content", input)
            return handleGetDirContent(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "search_repos",
        &mcp.Tool{
            Name:        "search_repos",
            Description: "Search repositories by query",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input SearchReposInput) (*mcp.CallToolResult, SearchReposOutput, error) {
            logToolCall("search_repos", input)
            return handleSearchRepos(ctx, client, cfg, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_repo",
        &mcp.Tool{
            Name:        "create_repo",
            Description: "Create a new repository for the authenticated Gitea user",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreateRepoInput) (*mcp.CallToolResult, CreateRepoOutput, error) {
            logToolCall("create_repo", input)
            return handleCreateRepo(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "fork_repo",
        &mcp.Tool{
            Name:        "fork_repo",
            Description: "Fork a repository to the authenticated user or specified owner",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ForkRepoInput) (*mcp.CallToolResult, ForkRepoOutput, error) {
            logToolCall("fork_repo", input)
            return handleForkRepo(ctx, cfg, input)
        })

    return count
}

func handleListRepositories(ctx context.Context, client *gitea.Client, cfg *config.Config, input ListReposInput) (*mcp.CallToolResult, ListReposOutput, error) {
    limit := effectiveLimit(input.Limit, cfg)
    repos, resp, err := client.ListMyRepos(gitea.ListReposOptions{
        ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
    })
    if err != nil {
        return nil, ListReposOutput{}, classifyError(resp, err)
    }
    out := ListReposOutput{Repositories: make([]RepoInfo, 0, len(repos))}
    for _, r := range repos {
        out.Repositories = append(out.Repositories, RepoInfo{
            FullName: r.FullName,
            HTMLURL:  r.HTMLURL,
            Private:  r.Private,
        })
    }
    return nil, out, nil
}

func handleGetDirContent(ctx context.Context, client *gitea.Client, input GetDirContentInput) (*mcp.CallToolResult, GetDirContentOutput, error) {
    contents, resp, err := client.ListContents(input.Owner, input.Repo, input.Ref, input.Path)
    if err != nil {
        return nil, GetDirContentOutput{}, classifyError(resp, err)
    }
    out := GetDirContentOutput{Entries: make([]DirEntry, 0, len(contents))}
    for _, c := range contents {
        out.Entries = append(out.Entries, DirEntry{
            Name: c.Name,
            Path: c.Path,
            Type: c.Type,
            Size: c.Size,
            SHA:  c.SHA,
        })
    }
    return nil, out, nil
}

func handleSearchRepos(ctx context.Context, client *gitea.Client, cfg *config.Config, input SearchReposInput) (*mcp.CallToolResult, SearchReposOutput, error) {
    limit := effectiveLimit(input.Limit, cfg)
    repos, resp, err := client.SearchRepos(gitea.SearchRepoOptions{
        Keyword:     input.Query,
        ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
    })
    if err != nil {
        return nil, SearchReposOutput{}, classifyError(resp, err)
    }
    out := SearchReposOutput{Repositories: make([]RepoInfo, 0, len(repos))}
    for _, r := range repos {
        out.Repositories = append(out.Repositories, RepoInfo{
            FullName: r.FullName,
            HTMLURL:  r.HTMLURL,
            Private:  r.Private,
        })
    }
    return nil, out, nil
}

func handleCreateRepo(ctx context.Context, client *gitea.Client, input CreateRepoInput) (*mcp.CallToolResult, CreateRepoOutput, error) {
    repo, resp, err := client.CreateRepo(gitea.CreateRepoOption{
        Name:        input.Name,
        Description: input.Description,
        Private:     input.Private,
        AutoInit:    input.AutoInit,
    })
    if err != nil {
        return nil, CreateRepoOutput{}, classifyError(resp, err)
    }
    return nil, CreateRepoOutput{
        FullName: repo.FullName,
        HTMLURL:  repo.HTMLURL,
    }, nil
}

// handleForkRepo uses a direct HTTP call because Gitea SDK v0.21.0 has no ForkRepo method.
func handleForkRepo(ctx context.Context, cfg *config.Config, input ForkRepoInput) (*mcp.CallToolResult, ForkRepoOutput, error) {
    url := fmt.Sprintf("%s/api/v1/repos/%s/%s/forks", cfg.Gitea.BaseURL, input.Owner, input.Repo)
    body := map[string]string{}
    if input.NewOwner != "" {
        body["organization"] = input.NewOwner
    }
    payload, _ := json.Marshal(body)

    req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
    if err != nil {
        return nil, ForkRepoOutput{}, fmt.Errorf("create request: %w", err)
    }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "token "+cfg.Gitea.Token)

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, ForkRepoOutput{}, fmt.Errorf("fork request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 400 {
        respBody, _ := io.ReadAll(resp.Body)
        return nil, ForkRepoOutput{}, fmt.Errorf("fork failed (status %d): %s", resp.StatusCode, string(respBody))
    }

    var repo struct {
        FullName string `json:"full_name"`
        HTMLURL  string `json:"html_url"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&repo); err != nil {
        return nil, ForkRepoOutput{}, fmt.Errorf("decode fork response: %w", err)
    }

    return nil, ForkRepoOutput{
        FullName: repo.FullName,
        HTMLURL:  repo.HTMLURL,
    }, nil
}
