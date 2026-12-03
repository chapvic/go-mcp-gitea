package tools

import (
    "context"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

type ListPullsInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    State string `json:"state,omitempty" jsonschema:"PR state: open, closed, all (default: open)"`
    Limit int    `json:"limit,omitempty" jsonschema:"maximum number of PRs to return"`
}

type PullInfo struct {
    Index int    `json:"index"`
    Title string `json:"title"`
    State string `json:"state"`
    URL   string `json:"url"`
}

type ListPullsOutput struct {
    PullRequests []PullInfo `json:"pull_requests"`
}

type GetPullInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Index int    `json:"index" jsonschema:"pull request index"`
}

type GetPullOutput struct {
    Index int    `json:"index"`
    Title string `json:"title"`
    Body  string `json:"body"`
    State string `json:"state"`
    URL   string `json:"url"`
}

type CreatePullInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Title string `json:"title" jsonschema:"PR title"`
    Head  string `json:"head" jsonschema:"source branch"`
    Base  string `json:"base" jsonschema:"target branch"`
    Body  string `json:"body,omitempty" jsonschema:"PR body"`
}

type CreatePullOutput struct {
    Index int    `json:"index"`
    URL   string `json:"url"`
}

type GetPullDiffInput struct {
    Owner  string `json:"owner" jsonschema:"repository owner"`
    Repo   string `json:"repo" jsonschema:"repository name"`
    Index  int    `json:"index" jsonschema:"pull request index"`
    Binary bool   `json:"binary,omitempty" jsonschema:"include binary file changes in the diff"`
}

type GetPullDiffOutput struct {
    Diff string `json:"diff"`
}

type MergePullInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Index int    `json:"index" jsonschema:"pull request index"`
    Style string `json:"style,omitempty" jsonschema:"merge style: merge, rebase, rebase-merge, squash (default: merge)"`
}

type ListPullReviewsInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Index int    `json:"index" jsonschema:"pull request index"`
}

type PullReviewInfo struct {
    ID           int64  `json:"id"`
    State        string `json:"state"`
    Body         string `json:"body"`
    ReviewerName string `json:"reviewer_name"`
    HTMLURL      string `json:"html_url"`
}

type ListPullReviewsOutput struct {
    Reviews []PullReviewInfo `json:"reviews"`
}

type CreatePullReviewInput struct {
    Owner    string `json:"owner" jsonschema:"repository owner"`
    Repo     string `json:"repo" jsonschema:"repository name"`
    Index    int    `json:"index" jsonschema:"pull request index"`
    State    string `json:"state" jsonschema:"review state: APPROVED, COMMENT, REQUEST_CHANGES"`
    Body     string `json:"body,omitempty" jsonschema:"review body"`
    CommitID string `json:"commit_id,omitempty" jsonschema:"commit SHA (optional)"`
}

type CreatePullReviewOutput struct {
    ID  int64  `json:"id"`
    URL string `json:"url"`
}

func RegisterPullTools(server *mcp.Server, client *gitea.Client, cfg *config.Config) int {
    count := 0

    count += registerToolIfEnabled(server, cfg, "list_pull_requests",
        &mcp.Tool{
            Name:        "list_pull_requests",
            Description: "List pull requests in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ListPullsInput) (*mcp.CallToolResult, ListPullsOutput, error) {
            logToolCall("list_pull_requests", input)
            return handleListPulls(ctx, client, cfg, input)
        })

    count += registerToolIfEnabled(server, cfg, "get_pull_request",
        &mcp.Tool{
            Name:        "get_pull_request",
            Description: "Get details of a specific pull request",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetPullInput) (*mcp.CallToolResult, GetPullOutput, error) {
            logToolCall("get_pull_request", input)
            return handleGetPull(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_pull_request",
        &mcp.Tool{
            Name:        "create_pull_request",
            Description: "Create a new pull request",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreatePullInput) (*mcp.CallToolResult, CreatePullOutput, error) {
            logToolCall("create_pull_request", input)
            return handleCreatePull(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "get_pull_request_diff",
        &mcp.Tool{
            Name:        "get_pull_request_diff",
            Description: "Get the diff of a pull request",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetPullDiffInput) (*mcp.CallToolResult, GetPullDiffOutput, error) {
            logToolCall("get_pull_request_diff", input)
            return handleGetPullDiff(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "merge_pull_request",
        &mcp.Tool{
            Name:        "merge_pull_request",
            Description: "Merge a pull request",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input MergePullInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("merge_pull_request", input)
            return handleMergePull(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "list_pull_request_reviews",
        &mcp.Tool{
            Name:        "list_pull_request_reviews",
            Description: "List reviews of a pull request",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ListPullReviewsInput) (*mcp.CallToolResult, ListPullReviewsOutput, error) {
            logToolCall("list_pull_request_reviews", input)
            return handleListPullReviews(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_pull_request_review",
        &mcp.Tool{
            Name:        "create_pull_request_review",
            Description: "Create a review for a pull request",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreatePullReviewInput) (*mcp.CallToolResult, CreatePullReviewOutput, error) {
            logToolCall("create_pull_request_review", input)
            return handleCreatePullReview(ctx, client, input)
        })

    return count
}

func handleListPulls(ctx context.Context, client *gitea.Client, cfg *config.Config, input ListPullsInput) (*mcp.CallToolResult, ListPullsOutput, error) {
    limit := effectiveLimit(input.Limit, cfg)
    state := gitea.StateOpen
    if input.State == "closed" {
        state = gitea.StateClosed
    } else if input.State == "all" {
        state = gitea.StateAll
    }

    pulls, resp, err := client.ListRepoPullRequests(input.Owner, input.Repo, gitea.ListPullRequestsOptions{
        State:       state,
        ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
    })
    if err != nil {
        return nil, ListPullsOutput{}, classifyError(resp, err)
    }

    out := ListPullsOutput{PullRequests: make([]PullInfo, 0, len(pulls))}
    for _, p := range pulls {
        out.PullRequests = append(out.PullRequests, PullInfo{
            Index: int(p.Index),
            Title: p.Title,
            State: string(p.State),
            URL:   p.HTMLURL,
        })
    }
    return nil, out, nil
}

func handleGetPull(ctx context.Context, client *gitea.Client, input GetPullInput) (*mcp.CallToolResult, GetPullOutput, error) {
    pr, resp, err := client.GetPullRequest(input.Owner, input.Repo, int64(input.Index))
    if err != nil {
        return nil, GetPullOutput{}, classifyError(resp, err)
    }
    return nil, GetPullOutput{
        Index: int(pr.Index),
        Title: pr.Title,
        Body:  pr.Body,
        State: string(pr.State),
        URL:   pr.HTMLURL,
    }, nil
}

func handleCreatePull(ctx context.Context, client *gitea.Client, input CreatePullInput) (*mcp.CallToolResult, CreatePullOutput, error) {
    pr, resp, err := client.CreatePullRequest(input.Owner, input.Repo, gitea.CreatePullRequestOption{
        Title: input.Title,
        Head:  input.Head,
        Base:  input.Base,
        Body:  input.Body,
    })
    if err != nil {
        return nil, CreatePullOutput{}, classifyError(resp, err)
    }
    return nil, CreatePullOutput{Index: int(pr.Index), URL: pr.HTMLURL}, nil
}

func handleGetPullDiff(ctx context.Context, client *gitea.Client, input GetPullDiffInput) (*mcp.CallToolResult, GetPullDiffOutput, error) {
    diff, resp, err := client.GetPullRequestDiff(input.Owner, input.Repo, int64(input.Index), gitea.PullRequestDiffOptions{
        Binary: input.Binary,
    })
    if err != nil {
        return nil, GetPullDiffOutput{}, classifyError(resp, err)
    }
    return nil, GetPullDiffOutput{Diff: string(diff)}, nil
}

func handleMergePull(ctx context.Context, client *gitea.Client, input MergePullInput) (*mcp.CallToolResult, struct{}, error) {
    style := gitea.MergeStyle(input.Style)
    if style == "" {
        style = gitea.MergeStyleMerge
    }
    _, resp, err := client.MergePullRequest(input.Owner, input.Repo, int64(input.Index), gitea.MergePullRequestOption{
        Style: style,
    })
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}

func handleListPullReviews(ctx context.Context, client *gitea.Client, input ListPullReviewsInput) (*mcp.CallToolResult, ListPullReviewsOutput, error) {
    reviews, resp, err := client.ListPullReviews(input.Owner, input.Repo, int64(input.Index), gitea.ListPullReviewsOptions{})
    if err != nil {
        return nil, ListPullReviewsOutput{}, classifyError(resp, err)
    }

    out := ListPullReviewsOutput{Reviews: make([]PullReviewInfo, 0, len(reviews))}
    for _, r := range reviews {
        reviewerName := ""
        if r.Reviewer != nil {
            reviewerName = r.Reviewer.UserName
        }
        out.Reviews = append(out.Reviews, PullReviewInfo{
            ID:           r.ID,
            State:        string(r.State),
            Body:         r.Body,
            ReviewerName: reviewerName,
            HTMLURL:      r.HTMLURL,
        })
    }
    return nil, out, nil
}

func handleCreatePullReview(ctx context.Context, client *gitea.Client, input CreatePullReviewInput) (*mcp.CallToolResult, CreatePullReviewOutput, error) {
    state := gitea.ReviewStateType(input.State)
    review, resp, err := client.CreatePullReview(input.Owner, input.Repo, int64(input.Index), gitea.CreatePullReviewOptions{
        State:    state,
        Body:     input.Body,
        CommitID: input.CommitID,
    })
    if err != nil {
        return nil, CreatePullReviewOutput{}, classifyError(resp, err)
    }
    return nil, CreatePullReviewOutput{
        ID:  review.ID,
        URL: review.HTMLURL,
    }, nil
}
