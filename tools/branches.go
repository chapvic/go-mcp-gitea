package tools

import (
    "context"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

type ListBranchesInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
}

type BranchInfo struct {
    Name   string `json:"name"`
    Commit string `json:"commit"`
}

type ListBranchesOutput struct {
    Branches []BranchInfo `json:"branches"`
}

type CreateBranchInput struct {
    Owner         string `json:"owner" jsonschema:"repository owner"`
    Repo          string `json:"repo" jsonschema:"repository name"`
    BranchName    string `json:"branch_name" jsonschema:"name of the new branch"`
    OldBranchName string `json:"old_branch_name" jsonschema:"name of the branch to create from"`
}

type CreateBranchOutput struct {
    Name string `json:"name"`
}

type DeleteBranchInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Name  string `json:"name" jsonschema:"name of the branch to delete"`
}

func RegisterBranchTools(server *mcp.Server, client *gitea.Client, cfg *config.Config) int {
    count := 0

    count += registerToolIfEnabled(server, cfg, "list_branches",
        &mcp.Tool{
            Name:        "list_branches",
            Description: "List all branches in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ListBranchesInput) (*mcp.CallToolResult, ListBranchesOutput, error) {
            logToolCall("list_branches", input)
            return handleListBranches(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_branch",
        &mcp.Tool{
            Name:        "create_branch",
            Description: "Create a new branch in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreateBranchInput) (*mcp.CallToolResult, CreateBranchOutput, error) {
            logToolCall("create_branch", input)
            return handleCreateBranch(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "delete_branch",
        &mcp.Tool{
            Name:        "delete_branch",
            Description: "Delete a branch from a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input DeleteBranchInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("delete_branch", input)
            return handleDeleteBranch(ctx, client, input)
        })

    return count
}

func handleListBranches(ctx context.Context, client *gitea.Client, input ListBranchesInput) (*mcp.CallToolResult, ListBranchesOutput, error) {
    branches, resp, err := client.ListRepoBranches(input.Owner, input.Repo, gitea.ListRepoBranchesOptions{})
    if err != nil {
        return nil, ListBranchesOutput{}, classifyError(resp, err)
    }

    out := ListBranchesOutput{Branches: make([]BranchInfo, 0, len(branches))}
    for _, b := range branches {
        commitSHA := ""
        if b.Commit != nil {
            commitSHA = b.Commit.ID
        }
        out.Branches = append(out.Branches, BranchInfo{
            Name:   b.Name,
            Commit: commitSHA,
        })
    }
    return nil, out, nil
}

func handleCreateBranch(ctx context.Context, client *gitea.Client, input CreateBranchInput) (*mcp.CallToolResult, CreateBranchOutput, error) {
    branch, resp, err := client.CreateBranch(input.Owner, input.Repo, gitea.CreateBranchOption{
        BranchName:    input.BranchName,
        OldBranchName: input.OldBranchName,
    })
    if err != nil {
        return nil, CreateBranchOutput{}, classifyError(resp, err)
    }
    return nil, CreateBranchOutput{Name: branch.Name}, nil
}

func handleDeleteBranch(ctx context.Context, client *gitea.Client, input DeleteBranchInput) (*mcp.CallToolResult, struct{}, error) {
    _, resp, err := client.DeleteRepoBranch(input.Owner, input.Repo, input.Name)
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}
