package tools

import (
    "context"

    "code.gitea.io/sdk/gitea"
    "github.com/modelcontextprotocol/go-sdk/mcp"

    "go-mcp-gitea/internal/config"
)

type GetMyUserInfoInput struct{}

type GetMyUserInfoOutput struct {
    ID       int64  `json:"id"`
    UserName string `json:"username"`
    FullName string `json:"full_name"`
    Email    string `json:"email"`
    IsAdmin  bool   `json:"is_admin"`
}

type GetUserOrgsInput struct{}

type OrgInfo struct {
    ID          int64  `json:"id"`
    UserName    string `json:"username"`
    FullName    string `json:"full_name"`
    Description string `json:"description"`
    Website     string `json:"website"`
    Location    string `json:"location"`
}

type GetUserOrgsOutput struct {
    Orgs []OrgInfo `json:"orgs"`
}

type SearchUsersInput struct {
    Query string `json:"query" jsonschema:"search query"`
    Limit int    `json:"limit,omitempty" jsonschema:"maximum number of users to return"`
}

type UserInfo struct {
    ID       int64  `json:"id"`
    UserName string `json:"username"`
    FullName string `json:"full_name"`
    Email    string `json:"email"`
    IsAdmin  bool   `json:"is_admin"`
}

type SearchUsersOutput struct {
    Users []UserInfo `json:"users"`
}

type GetServerVersionInput struct{}

type GetServerVersionOutput struct {
    Version string `json:"version"`
}

type ListOrgTeamsInput struct {
    Org   string `json:"org" jsonschema:"organization name"`
    Limit int    `json:"limit,omitempty" jsonschema:"maximum number of teams to return"`
}

type TeamInfo struct {
    ID          int64  `json:"id"`
    Name        string `json:"name"`
    Description string `json:"description"`
    Permission  string `json:"permission"`
}

type ListOrgTeamsOutput struct {
    Teams []TeamInfo `json:"teams"`
}

func RegisterUserTools(server *mcp.Server, client *gitea.Client, cfg *config.Config) int {
    count := 0

    count += registerToolIfEnabled(server, cfg, "get_my_user_info",
        &mcp.Tool{
            Name:        "get_my_user_info",
            Description: "Get information about the currently authenticated Gitea user",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetMyUserInfoInput) (*mcp.CallToolResult, GetMyUserInfoOutput, error) {
            logToolCall("get_my_user_info", input)
            return handleGetMyUserInfo(ctx, client)
        })

    count += registerToolIfEnabled(server, cfg, "get_user_orgs",
        &mcp.Tool{
            Name:        "get_user_orgs",
            Description: "List organizations of the currently authenticated Gitea user",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetUserOrgsInput) (*mcp.CallToolResult, GetUserOrgsOutput, error) {
            logToolCall("get_user_orgs", input)
            return handleGetUserOrgs(ctx, client, cfg)
        })

    count += registerToolIfEnabled(server, cfg, "search_users",
        &mcp.Tool{
            Name:        "search_users",
            Description: "Search Gitea users by query",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input SearchUsersInput) (*mcp.CallToolResult, SearchUsersOutput, error) {
            logToolCall("search_users", input)
            return handleSearchUsers(ctx, client, cfg, input)
        })

    count += registerToolIfEnabled(server, cfg, "get_server_version",
        &mcp.Tool{
            Name:        "get_server_version",
            Description: "Get the version of the Gitea server",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input GetServerVersionInput) (*mcp.CallToolResult, GetServerVersionOutput, error) {
            logToolCall("get_server_version", input)
            return handleGetServerVersion(ctx, client)
        })

    count += registerToolIfEnabled(server, cfg, "list_org_teams",
        &mcp.Tool{
            Name:        "list_org_teams",
            Description: "List teams of an organization",
        },
        func(ctx context.Context, req *mcp.CallToolRequest, input ListOrgTeamsInput) (*mcp.CallToolResult, ListOrgTeamsOutput, error) {
            logToolCall("list_org_teams", input)
            return handleListOrgTeams(ctx, client, cfg, input)
        })

    return count
}

func handleGetMyUserInfo(ctx context.Context, client *gitea.Client) (*mcp.CallToolResult, GetMyUserInfoOutput, error) {
    user, resp, err := client.GetMyUserInfo()
    if err != nil {
        return nil, GetMyUserInfoOutput{}, classifyError(resp, err)
    }
    return nil, GetMyUserInfoOutput{
        ID:       user.ID,
        UserName: user.UserName,
        FullName: user.FullName,
        Email:    user.Email,
        IsAdmin:  user.IsAdmin,
    }, nil
}

func handleGetUserOrgs(ctx context.Context, client *gitea.Client, cfg *config.Config) (*mcp.CallToolResult, GetUserOrgsOutput, error) {
    orgs, resp, err := client.ListMyOrgs(gitea.ListOrgsOptions{
        ListOptions: gitea.ListOptions{Page: 1, PageSize: cfg.Behavior.DefaultRepoLimit},
    })
    if err != nil {
        return nil, GetUserOrgsOutput{}, classifyError(resp, err)
    }
    out := GetUserOrgsOutput{Orgs: make([]OrgInfo, 0, len(orgs))}
    for _, o := range orgs {
        out.Orgs = append(out.Orgs, OrgInfo{
            ID:          o.ID,
            UserName:    o.UserName,
            FullName:    o.FullName,
            Description: o.Description,
            Website:     o.Website,
            Location:    o.Location,
        })
    }
    return nil, out, nil
}

func handleSearchUsers(ctx context.Context, client *gitea.Client, cfg *config.Config, input SearchUsersInput) (*mcp.CallToolResult, SearchUsersOutput, error) {
    limit := effectiveLimit(input.Limit, cfg)
    users, resp, err := client.SearchUsers(gitea.SearchUsersOption{
        KeyWord:     input.Query,
        ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
    })
    if err != nil {
        return nil, SearchUsersOutput{}, classifyError(resp, err)
    }
    out := SearchUsersOutput{Users: make([]UserInfo, 0, len(users))}
    for _, u := range users {
        out.Users = append(out.Users, UserInfo{
            ID:       u.ID,
            UserName: u.UserName,
            FullName: u.FullName,
            Email:    u.Email,
            IsAdmin:  u.IsAdmin,
        })
    }
    return nil, out, nil
}

func handleGetServerVersion(ctx context.Context, client *gitea.Client) (*mcp.CallToolResult, GetServerVersionOutput, error) {
    version, resp, err := client.ServerVersion()
    if err != nil {
        return nil, GetServerVersionOutput{}, classifyError(resp, err)
    }
    return nil, GetServerVersionOutput{Version: version}, nil
}

func handleListOrgTeams(ctx context.Context, client *gitea.Client, cfg *config.Config, input ListOrgTeamsInput) (*mcp.CallToolResult, ListOrgTeamsOutput, error) {
    limit := effectiveLimit(input.Limit, cfg)
    teams, resp, err := client.ListOrgTeams(input.Org, gitea.ListTeamsOptions{
        ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
    })
    if err != nil {
        return nil, ListOrgTeamsOutput{}, classifyError(resp, err)
    }
    out := ListOrgTeamsOutput{Teams: make([]TeamInfo, 0, len(teams))}
    for _, t := range teams {
        out.Teams = append(out.Teams, TeamInfo{
            ID:          t.ID,
            Name:        t.Name,
            Description: t.Description,
            Permission:  string(t.Permission),
        })
    }
    return nil, out, nil
}
