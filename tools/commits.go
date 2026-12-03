package tools

import (
    "context"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

type ListCommitsInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Limit int    `json:"limit,omitempty" jsonschema:"maximum number of commits to return"`
}

type CommitInfo struct {
    SHA     string `json:"sha"`
    Message string `json:"message"`
    Author  string `json:"author"`
}

type ListCommitsOutput struct {
    Commits []CommitInfo `json:"commits"`
}

type GetCommitInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    SHA   string `json:"sha" jsonschema:"commit SHA"`
}

type GetCommitOutput struct {
    SHA     string   `json:"sha"`
    Message string   `json:"message"`
    Author  string   `json:"author"`
    Files   []string `json:"files,omitempty"`
}

func RegisterCommitTools(server *mcp.Server, client *gitea.Client, cfg *config.Config) int {
    count := 0

    count += registerToolIfEnabled(server, cfg, "list_commits",
        &mcp.Tool{
            Name:        "list_commits",
            Description: "List commits in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ListCommitsInput) (*mcp.CallToolResult, ListCommitsOutput, error) {
            logToolCall("list_commits", input)
            return handleListCommits(ctx, client, cfg, input)
        })

    count += registerToolIfEnabled(server, cfg, "get_commit",
        &mcp.Tool{
            Name:        "get_commit",
            Description: "Get details of a specific commit",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetCommitInput) (*mcp.CallToolResult, GetCommitOutput, error) {
            logToolCall("get_commit", input)
            return handleGetCommit(ctx, client, input)
        })

    return count
}

func handleListCommits(ctx context.Context, client *gitea.Client, cfg *config.Config, input ListCommitsInput) (*mcp.CallToolResult, ListCommitsOutput, error) {
    limit := effectiveLimit(input.Limit, cfg)
    commits, resp, err := client.ListRepoCommits(input.Owner, input.Repo, gitea.ListCommitOptions{
        ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
    })
    if err != nil {
        return nil, ListCommitsOutput{}, classifyError(resp, err)
    }

    out := ListCommitsOutput{Commits: make([]CommitInfo, 0, len(commits))}
    for _, c := range commits {
        author := ""
        if c.RepoCommit != nil && c.RepoCommit.Author != nil {
            author = c.RepoCommit.Author.Name
        }
        message := ""
        if c.RepoCommit != nil {
            message = c.RepoCommit.Message
        }
        out.Commits = append(out.Commits, CommitInfo{
            SHA:     c.SHA,
            Message: message,
            Author:  author,
        })
    }
    return nil, out, nil
}

func handleGetCommit(ctx context.Context, client *gitea.Client, input GetCommitInput) (*mcp.CallToolResult, GetCommitOutput, error) {
    commit, resp, err := client.GetSingleCommit(input.Owner, input.Repo, input.SHA)
    if err != nil {
        return nil, GetCommitOutput{}, classifyError(resp, err)
    }

    out := GetCommitOutput{
        SHA: commit.SHA,
    }
    if commit.RepoCommit != nil {
        out.Message = commit.RepoCommit.Message
        if commit.RepoCommit.Author != nil {
            out.Author = commit.RepoCommit.Author.Name
        }
    }
    if commit.Files != nil {
        for _, f := range commit.Files {
            out.Files = append(out.Files, f.Filename)
        }
    }
    return nil, out, nil
}
