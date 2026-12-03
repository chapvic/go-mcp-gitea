package tools

import (
    "context"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

type ListIssuesInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    State string `json:"state,omitempty" jsonschema:"issue state: open, closed, all (default: open)"`
    Limit int    `json:"limit,omitempty" jsonschema:"maximum number of issues to return"`
}

type IssueInfo struct {
    Index int    `json:"index"`
    Title string `json:"title"`
    State string `json:"state"`
    URL   string `json:"url"`
}

type ListIssuesOutput struct {
    Issues []IssueInfo `json:"issues"`
}

type GetIssueInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Index int    `json:"index" jsonschema:"issue index"`
}

type GetIssueOutput struct {
    Index int    `json:"index"`
    Title string `json:"title"`
    Body  string `json:"body"`
    State string `json:"state"`
    URL   string `json:"url"`
}

type CreateIssueInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Title string `json:"title" jsonschema:"issue title"`
    Body  string `json:"body,omitempty" jsonschema:"issue body"`
}

type CreateIssueOutput struct {
    Index int    `json:"index"`
    URL   string `json:"url"`
}

type CreateIssueCommentInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Index int    `json:"index" jsonschema:"issue index"`
    Body  string `json:"body" jsonschema:"comment body"`
}

type EditIssueInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Index int    `json:"index" jsonschema:"issue index"`
    Title string `json:"title,omitempty" jsonschema:"new title (empty to keep)"`
    Body  string `json:"body,omitempty" jsonschema:"new body (empty to keep)"`
    State string `json:"state,omitempty" jsonschema:"new state: open or closed (empty to keep)"`
}

type EditIssueCommentInput struct {
    Owner     string `json:"owner" jsonschema:"repository owner"`
    Repo      string `json:"repo" jsonschema:"repository name"`
    CommentID int64  `json:"comment_id" jsonschema:"comment ID"`
    Body      string `json:"body" jsonschema:"new comment body"`
}

func RegisterIssueTools(server *mcp.Server, client *gitea.Client, cfg *config.Config) int {
    count := 0

    count += registerToolIfEnabled(server, cfg, "list_issues",
        &mcp.Tool{
            Name:        "list_issues",
            Description: "List issues in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, ListIssuesOutput, error) {
            logToolCall("list_issues", input)
            return handleListIssues(ctx, client, cfg, input)
        })

    count += registerToolIfEnabled(server, cfg, "get_issue",
        &mcp.Tool{
            Name:        "get_issue",
            Description: "Get details of a specific issue",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetIssueInput) (*mcp.CallToolResult, GetIssueOutput, error) {
            logToolCall("get_issue", input)
            return handleGetIssue(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_issue",
        &mcp.Tool{
            Name:        "create_issue",
            Description: "Create a new issue in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreateIssueInput) (*mcp.CallToolResult, CreateIssueOutput, error) {
            logToolCall("create_issue", input)
            return handleCreateIssue(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_issue_comment",
        &mcp.Tool{
            Name:        "create_issue_comment",
            Description: "Add a comment to an issue",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreateIssueCommentInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("create_issue_comment", input)
            return handleCreateIssueComment(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "edit_issue",
        &mcp.Tool{
            Name:        "edit_issue",
            Description: "Edit an existing issue",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input EditIssueInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("edit_issue", input)
            return handleEditIssue(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "edit_issue_comment",
        &mcp.Tool{
            Name:        "edit_issue_comment",
            Description: "Edit an issue comment",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input EditIssueCommentInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("edit_issue_comment", input)
            return handleEditIssueComment(ctx, client, input)
        })

    return count
}

func handleListIssues(ctx context.Context, client *gitea.Client, cfg *config.Config, input ListIssuesInput) (*mcp.CallToolResult, ListIssuesOutput, error) {
    limit := effectiveLimit(input.Limit, cfg)
    state := gitea.StateOpen
    if input.State == "closed" {
        state = gitea.StateClosed
    } else if input.State == "all" {
        state = gitea.StateAll
    }

    issues, resp, err := client.ListRepoIssues(input.Owner, input.Repo, gitea.ListIssueOption{
        State:       state,
        ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
    })
    if err != nil {
        return nil, ListIssuesOutput{}, classifyError(resp, err)
    }

    out := ListIssuesOutput{Issues: make([]IssueInfo, 0, len(issues))}
    for _, i := range issues {
        out.Issues = append(out.Issues, IssueInfo{
            Index: int(i.Index),
            Title: i.Title,
            State: string(i.State),
            URL:   i.HTMLURL,
        })
    }
    return nil, out, nil
}

func handleGetIssue(ctx context.Context, client *gitea.Client, input GetIssueInput) (*mcp.CallToolResult, GetIssueOutput, error) {
    issue, resp, err := client.GetIssue(input.Owner, input.Repo, int64(input.Index))
    if err != nil {
        return nil, GetIssueOutput{}, classifyError(resp, err)
    }
    return nil, GetIssueOutput{
        Index: int(issue.Index),
        Title: issue.Title,
        Body:  issue.Body,
        State: string(issue.State),
        URL:   issue.HTMLURL,
    }, nil
}

func handleCreateIssue(ctx context.Context, client *gitea.Client, input CreateIssueInput) (*mcp.CallToolResult, CreateIssueOutput, error) {
    issue, resp, err := client.CreateIssue(input.Owner, input.Repo, gitea.CreateIssueOption{
        Title: input.Title,
        Body:  input.Body,
    })
    if err != nil {
        return nil, CreateIssueOutput{}, classifyError(resp, err)
    }
    return nil, CreateIssueOutput{Index: int(issue.Index), URL: issue.HTMLURL}, nil
}

func handleCreateIssueComment(ctx context.Context, client *gitea.Client, input CreateIssueCommentInput) (*mcp.CallToolResult, struct{}, error) {
    _, resp, err := client.CreateIssueComment(input.Owner, input.Repo, int64(input.Index), gitea.CreateIssueCommentOption{
        Body: input.Body,
    })
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}

func handleEditIssue(ctx context.Context, client *gitea.Client, input EditIssueInput) (*mcp.CallToolResult, struct{}, error) {
    opt := gitea.EditIssueOption{}
    if input.Title != "" {
        opt.Title = input.Title
    }
    if input.Body != "" {
        body := input.Body
        opt.Body = &body
    }
    if input.State != "" {
        state := gitea.StateType(input.State)
        opt.State = &state
    }
    _, resp, err := client.EditIssue(input.Owner, input.Repo, int64(input.Index), opt)
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}

func handleEditIssueComment(ctx context.Context, client *gitea.Client, input EditIssueCommentInput) (*mcp.CallToolResult, struct{}, error) {
    _, resp, err := client.EditIssueComment(input.Owner, input.Repo, input.CommentID, gitea.EditIssueCommentOption{
        Body: input.Body,
    })
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}
