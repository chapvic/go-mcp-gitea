package tools

import (
    "context"
    "encoding/base64"
    "fmt"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

type GetFileInput struct {
    Owner string `json:"owner" jsonschema:"repository owner"`
    Repo  string `json:"repo" jsonschema:"repository name"`
    Path  string `json:"path" jsonschema:"file path inside the repository"`
    Ref   string `json:"ref,omitempty" jsonschema:"branch or commit (default: default branch)"`
}

type GetFileOutput struct {
    Path    string `json:"path"`
    Content string `json:"content"`
    SHA     string `json:"sha"`
}

type CreateUpdateFileInput struct {
    Owner   string `json:"owner" jsonschema:"repository owner"`
    Repo    string `json:"repo" jsonschema:"repository name"`
    Path    string `json:"path" jsonschema:"file path inside the repository"`
    Content string `json:"content" jsonschema:"file content (plain text, will be base64-encoded)"`
    Message string `json:"message" jsonschema:"commit message"`
    Branch  string `json:"branch,omitempty" jsonschema:"branch to commit to (default: default branch)"`
    SHA     string `json:"sha,omitempty" jsonschema:"SHA of the existing file when updating; required to overwrite an existing file"`
}

type DeleteFileInput struct {
    Owner   string `json:"owner" jsonschema:"repository owner"`
    Repo    string `json:"repo" jsonschema:"repository name"`
    Path    string `json:"path" jsonschema:"file path inside the repository"`
    Message string `json:"message" jsonschema:"commit message"`
    Branch  string `json:"branch,omitempty" jsonschema:"branch to commit to (default: default branch)"`
    SHA     string `json:"sha" jsonschema:"SHA of the file to delete"`
}

func RegisterFileTools(server *mcp.Server, client *gitea.Client, cfg *config.Config) int {
    count := 0

    count += registerToolIfEnabled(server, cfg, "get_file_content",
        &mcp.Tool{
            Name:        "get_file_content",
            Description: "Get the content and metadata of a file in a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetFileInput) (*mcp.CallToolResult, GetFileOutput, error) {
            logToolCall("get_file_content", input)
            return handleGetFileContent(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "create_or_update_file",
        &mcp.Tool{
            Name:        "create_or_update_file",
            Description: "Create or update a file in a repository. When updating an existing file, provide its SHA.",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input CreateUpdateFileInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("create_or_update_file", input)
            return handleCreateOrUpdateFile(ctx, client, input)
        })

    count += registerToolIfEnabled(server, cfg, "delete_file",
        &mcp.Tool{
            Name:        "delete_file",
            Description: "Delete a file from a repository",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input DeleteFileInput) (*mcp.CallToolResult, struct{}, error) {
            logToolCall("delete_file", input)
            return handleDeleteFile(ctx, client, input)
        })

    return count
}

func handleGetFileContent(ctx context.Context, client *gitea.Client, input GetFileInput) (*mcp.CallToolResult, GetFileOutput, error) {
    file, resp, err := client.GetContents(input.Owner, input.Repo, input.Ref, input.Path)
    if err != nil {
        return nil, GetFileOutput{}, classifyError(resp, err)
    }

    decoded := ""
    if file.Content != nil {
        raw, err := base64.StdEncoding.DecodeString(*file.Content)
        if err != nil {
            return nil, GetFileOutput{}, fmt.Errorf("decode content: %w", err)
        }
        decoded = string(raw)
    }

    return nil, GetFileOutput{
        Path:    file.Path,
        Content: decoded,
        SHA:     file.SHA,
    }, nil
}

func handleCreateOrUpdateFile(ctx context.Context, client *gitea.Client, input CreateUpdateFileInput) (*mcp.CallToolResult, struct{}, error) {
    if input.SHA != "" {
        updateOpts := gitea.UpdateFileOptions{
            FileOptions: gitea.FileOptions{
                Message:    input.Message,
                BranchName: input.Branch,
            },
            Content: base64.StdEncoding.EncodeToString([]byte(input.Content)),
            SHA:     input.SHA,
        }
        _, resp, err := client.UpdateFile(input.Owner, input.Repo, input.Path, updateOpts)
        if err != nil {
            return nil, struct{}{}, classifyError(resp, err)
        }
        return nil, struct{}{}, nil
    }

    // No SHA provided: check if the file already exists.
    existing, resp, err := client.GetContents(input.Owner, input.Repo, input.Branch, input.Path)
    if err == nil && existing != nil {
        return nil, struct{}{}, fmt.Errorf(
            "file %q already exists (sha=%s); provide sha in the request to update it",
            input.Path, existing.SHA,
        )
    }
    // If the error is not 404, classify and return it. 404 means "file not found", which is fine.
    if err != nil && resp != nil && resp.StatusCode != 404 {
        return nil, struct{}{}, classifyError(resp, err)
    }

    opts := gitea.CreateFileOptions{
        FileOptions: gitea.FileOptions{
            Message:    input.Message,
            BranchName: input.Branch,
        },
        Content: base64.StdEncoding.EncodeToString([]byte(input.Content)),
    }
    _, resp, err = client.CreateFile(input.Owner, input.Repo, input.Path, opts)
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}

func handleDeleteFile(ctx context.Context, client *gitea.Client, input DeleteFileInput) (*mcp.CallToolResult, struct{}, error) {
    opts := gitea.DeleteFileOptions{
        FileOptions: gitea.FileOptions{
            Message:    input.Message,
            BranchName: input.Branch,
        },
        SHA: input.SHA,
    }
    resp, err := client.DeleteFile(input.Owner, input.Repo, input.Path, opts)
    if err != nil {
        return nil, struct{}{}, classifyError(resp, err)
    }
    return nil, struct{}{}, nil
}
