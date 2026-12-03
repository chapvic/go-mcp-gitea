package tools

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

type ListReleasesInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Limit int    `json:"limit,omitempty" jsonschema:"maximum number of releases to return"`
}

type ReleaseInfo struct {
    ID      int64  `json:"id"`
    TagName string `json:"tag_name"`
    Name    string `json:"name"`
    URL     string `json:"url"`
}

type ListReleasesOutput struct {
    Releases []ReleaseInfo `json:"releases"`
}

type CreateReleaseInput struct {
    Owner   string `json:"owner" jsonschema:"repository owner"`
    Repo    string `json:"repo" jsonschema:"repository name"`
    TagName string `json:"tag_name" jsonschema:"tag name for the release"`
    Name    string `json:"name" jsonschema:"release title"`
    Body    string `json:"body,omitempty" jsonschema:"release notes"`
}

type CreateReleaseOutput struct {
    ID  int64  `json:"id"`
    URL string `json:"url"`
}

type GetReleaseInput struct {
    Owner   string `json:"owner" jsonschema:"repository owner"`
    Repo    string `json:"repo" jsonschema:"repository name"`
    TagName string `json:"tag_name" jsonschema:"tag name of the release"`
}

type GetReleaseOutput struct {
    ID      int64  `json:"id"`
    TagName string `json:"tag_name"`
    Name    string `json:"name"`
    Body    string `json:"body"`
    URL     string `json:"url"`
}

type GetLatestReleaseInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
}

type GetLatestReleaseOutput struct {
    ID      int64  `json:"id"`
    TagName string `json:"tag_name"`
    Name    string `json:"name"`
    Body    string `json:"body"`
    URL     string `json:"url"`
}

type DeleteReleaseInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    ID    int64  `json:"id" jsonschema:"release ID"`
}

type ListTagsInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Limit int    `json:"limit,omitempty" jsonschema:"maximum number of tags to return"`
}

type TagInfo struct {
    Name   string `json:"name"`
    Commit string `json:"commit"`
}

type ListTagsOutput struct {
    Tags []TagInfo `json:"tags"`
}

type CreateTagInput struct {
    Owner   string `json:"owner" jsonschema:"repository owner"`
    Repo    string `json:"repo" jsonschema:"repository name"`
    TagName string `json:"tag_name" jsonschema:"name of the tag"`
    Target  string `json:"target,omitempty" jsonschema:"target commit SHA or branch (default: default branch)"`
}

type CreateTagOutput struct {
    Name string `json:"name"`
}

type DeleteTagInput struct {
    Owner   string `json:"owner" jsonschema:"repository owner"`
    Repo    string `json:"repo" jsonschema:"repository name"`
    TagName string `json:"tag_name" jsonschema:"name of the tag to delete"`
}

type GetTagInput struct {
    Owner   string `json:"owner" jsonschema:"repository owner"`
    Repo    string `json:"repo" jsonschema:"repository name"`
    TagName string `json:"tag_name" jsonschema:"name of the tag"`
}

type GetTagOutput struct {
    Name   string `json:"name"`
    Commit string `json:"commit"`
}

func RegisterReleaseTools(server *mcp.Server, client *gitea.Client, cfg *config.Config) int {
    count := 0

    count += registerToolIfEnabled(server, cfg, "list_releases",
        &mcp.Tool{
            Name:        "list_releases",
            Description: "List releases in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ListReleasesInput) (*mcp.CallToolResult, ListReleasesOutput, error) {
            logToolCall("list_releases", input)
            return handleListReleases(ctx, client, cfg, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_release",
        &mcp.Tool{
            Name:        "create_release",
            Description: "Create a new release in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreateReleaseInput) (*mcp.CallToolResult, CreateReleaseOutput, error) {
            logToolCall("create_release", input)
            return handleCreateRelease(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "get_release",
        &mcp.Tool{
            Name:        "get_release",
            Description: "Get a release by tag name",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetReleaseInput) (*mcp.CallToolResult, GetReleaseOutput, error) {
            logToolCall("get_release", input)
            return handleGetRelease(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "get_latest_release",
        &mcp.Tool{
            Name:        "get_latest_release",
            Description: "Get the latest release of a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetLatestReleaseInput) (*mcp.CallToolResult, GetLatestReleaseOutput, error) {
            logToolCall("get_latest_release", input)
            return handleGetLatestRelease(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "delete_release",
        &mcp.Tool{
            Name:        "delete_release",
            Description: "Delete a release from a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input DeleteReleaseInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("delete_release", input)
            return handleDeleteRelease(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "list_tags",
        &mcp.Tool{
            Name:        "list_tags",
            Description: "List tags in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ListTagsInput) (*mcp.CallToolResult, ListTagsOutput, error) {
            logToolCall("list_tags", input)
            return handleListTags(ctx, client, cfg, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_tag",
        &mcp.Tool{
            Name:        "create_tag",
            Description: "Create a new tag in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreateTagInput) (*mcp.CallToolResult, CreateTagOutput, error) {
            logToolCall("create_tag", input)
            return handleCreateTag(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "delete_tag",
        &mcp.Tool{
            Name:        "delete_tag",
            Description: "Delete a tag from a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input DeleteTagInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("delete_tag", input)
            return handleDeleteTag(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "get_tag",
        &mcp.Tool{
            Name:        "get_tag",
            Description: "Get a specific tag by name",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetTagInput) (*mcp.CallToolResult, GetTagOutput, error) {
            logToolCall("get_tag", input)
            return handleGetTag(ctx, cfg, input)
        })

    return count
}

func handleListReleases(ctx context.Context, client *gitea.Client, cfg *config.Config, input ListReleasesInput) (*mcp.CallToolResult, ListReleasesOutput, error) {
    limit := effectiveLimit(input.Limit, cfg)
    releases, resp, err := client.ListReleases(input.Owner, input.Repo, gitea.ListReleasesOptions{
        ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
    })
    if err != nil {
        return nil, ListReleasesOutput{}, classifyError(resp, err)
    }
    out := ListReleasesOutput{Releases: make([]ReleaseInfo, 0, len(releases))}
    for _, r := range releases {
        out.Releases = append(out.Releases, ReleaseInfo{
            ID:      r.ID,
            TagName: r.TagName,
            Name:    r.Title,
            URL:     r.HTMLURL,
        })
    }
    return nil, out, nil
}

func handleCreateRelease(ctx context.Context, client *gitea.Client, input CreateReleaseInput) (*mcp.CallToolResult, CreateReleaseOutput, error) {
    release, resp, err := client.CreateRelease(input.Owner, input.Repo, gitea.CreateReleaseOption{
        TagName: input.TagName,
        Title:   input.Name,
        Note:    input.Body,
    })
    if err != nil {
        return nil, CreateReleaseOutput{}, classifyError(resp, err)
    }
    return nil, CreateReleaseOutput{
        ID:  release.ID,
        URL: release.HTMLURL,
    }, nil
}

func handleGetRelease(ctx context.Context, client *gitea.Client, input GetReleaseInput) (*mcp.CallToolResult, GetReleaseOutput, error) {
    release, resp, err := client.GetReleaseByTag(input.Owner, input.Repo, input.TagName)
    if err != nil {
        return nil, GetReleaseOutput{}, classifyError(resp, err)
    }
    return nil, GetReleaseOutput{
        ID:      release.ID,
        TagName: release.TagName,
        Name:    release.Title,
        Body:    release.Note,
        URL:     release.HTMLURL,
    }, nil
}

func handleGetLatestRelease(ctx context.Context, client *gitea.Client, input GetLatestReleaseInput) (*mcp.CallToolResult, GetLatestReleaseOutput, error) {
    release, resp, err := client.GetLatestRelease(input.Owner, input.Repo)
    if err != nil {
        return nil, GetLatestReleaseOutput{}, classifyError(resp, err)
    }
    return nil, GetLatestReleaseOutput{
        ID:      release.ID,
        TagName: release.TagName,
        Name:    release.Title,
        Body:    release.Note,
        URL:     release.HTMLURL,
    }, nil
}

func handleDeleteRelease(ctx context.Context, client *gitea.Client, input DeleteReleaseInput) (*mcp.CallToolResult, struct{}, error) {
    resp, err := client.DeleteRelease(input.Owner, input.Repo, input.ID)
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}

func handleListTags(ctx context.Context, client *gitea.Client, cfg *config.Config, input ListTagsInput) (*mcp.CallToolResult, ListTagsOutput, error) {
    limit := effectiveLimit(input.Limit, cfg)
    tags, resp, err := client.ListRepoTags(input.Owner, input.Repo, gitea.ListRepoTagsOptions{
        ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
    })
    if err != nil {
        return nil, ListTagsOutput{}, classifyError(resp, err)
    }
    out := ListTagsOutput{Tags: make([]TagInfo, 0, len(tags))}
    for _, t := range tags {
        commitSHA := ""
        if t.Commit != nil {
            commitSHA = t.Commit.SHA
        }
        out.Tags = append(out.Tags, TagInfo{
            Name:   t.Name,
            Commit: commitSHA,
        })
    }
    return nil, out, nil
}

func handleCreateTag(ctx context.Context, client *gitea.Client, input CreateTagInput) (*mcp.CallToolResult, CreateTagOutput, error) {
    tag, resp, err := client.CreateTag(input.Owner, input.Repo, gitea.CreateTagOption{
        TagName: input.TagName,
        Target:  input.Target,
    })
    if err != nil {
        return nil, CreateTagOutput{}, classifyError(resp, err)
    }
    return nil, CreateTagOutput{Name: tag.Name}, nil
}

func handleDeleteTag(ctx context.Context, client *gitea.Client, input DeleteTagInput) (*mcp.CallToolResult, struct{}, error) {
    resp, err := client.DeleteTag(input.Owner, input.Repo, input.TagName)
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}

// handleGetTag uses a direct HTTP call because Gitea SDK v0.21.0 has no method for a single tag.
func handleGetTag(ctx context.Context, cfg *config.Config, input GetTagInput) (*mcp.CallToolResult, GetTagOutput, error) {
    url := fmt.Sprintf("%s/api/v1/repos/%s/%s/tags/%s", cfg.Gitea.BaseURL, input.Owner, input.Repo, input.TagName)
    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return nil, GetTagOutput{}, fmt.Errorf("create request: %w", err)
    }
    req.Header.Set("Authorization", "token "+cfg.Gitea.Token)

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, GetTagOutput{}, fmt.Errorf("get tag request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 400 {
        respBody, _ := io.ReadAll(resp.Body)
        return nil, GetTagOutput{}, fmt.Errorf("get tag failed (status %d): %s", resp.StatusCode, string(respBody))
    }

    var tag struct {
        Name   string `json:"name"`
        Commit struct {
            SHA string `json:"sha"`
        } `json:"commit"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&tag); err != nil {
        return nil, GetTagOutput{}, fmt.Errorf("decode tag response: %w", err)
    }

    return nil, GetTagOutput{
        Name:   tag.Name,
        Commit: tag.Commit.SHA,
    }, nil
}
