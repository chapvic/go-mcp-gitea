package tools

import (
    "context"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

type CreateRepoActionSecretInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Name  string `json:"name" jsonschema:"secret name"`
    Data  string `json:"data" jsonschema:"secret value"`
}

type CreateRepoActionVariableInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Name  string `json:"name" jsonschema:"variable name"`
    Value string `json:"value" jsonschema:"variable value"`
}

func RegisterActionTools(server *mcp.Server, client *gitea.Client, cfg *config.Config) int {
    count := 0

    count += registerToolIfEnabled(server, cfg, "create_repo_action_secret",
        &mcp.Tool{
            Name:        "create_repo_action_secret",
            Description: "Create or update a repository-level Actions secret",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreateRepoActionSecretInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("create_repo_action_secret", input)
            return handleCreateRepoActionSecret(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_repo_action_variable",
        &mcp.Tool{
            Name:        "create_repo_action_variable",
            Description: "Create or update a repository-level Actions variable",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreateRepoActionVariableInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("create_repo_action_variable", input)
            return handleCreateRepoActionVariable(ctx, client, input)
        })

    return count
}

func handleCreateRepoActionSecret(ctx context.Context, client *gitea.Client, input CreateRepoActionSecretInput) (*mcp.CallToolResult, struct{}, error) {
    resp, err := client.CreateRepoActionSecret(input.Owner, input.Repo, gitea.CreateSecretOption{
        Name: input.Name,
        Data: input.Data,
    })
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}

func handleCreateRepoActionVariable(ctx context.Context, client *gitea.Client, input CreateRepoActionVariableInput) (*mcp.CallToolResult, struct{}, error) {
    resp, err := client.CreateRepoActionVariable(input.Owner, input.Repo, input.Name, input.Value)
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}
