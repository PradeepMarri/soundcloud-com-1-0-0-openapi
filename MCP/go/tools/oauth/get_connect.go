package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/soundcloud-public-api-specification/mcp-server/config"
	"github.com/soundcloud-public-api-specification/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func Get_connectHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["client_id"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("client_id=%v", val))
		}
		if val, ok := args["redirect_uri"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("redirect_uri=%v", val))
		}
		if val, ok := args["response_type"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("response_type=%v", val))
		}
		if val, ok := args["scope"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("scope=%v", val))
		}
		if val, ok := args["state"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("state=%v", val))
		}
		// Handle multiple authentication parameters
		if cfg.BearerToken != "" {
			queryParams = append(queryParams, fmt.Sprintf("secret_token=%s", cfg.BearerToken))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/connect%s", cfg.BaseURL, queryString)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		// Handle multiple authentication parameters
		// API key already added to query string
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateGet_connectTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_connect",
		mcp.WithDescription("The OAuth2 authorization endpoint. Your app redirects a user to this endpoint, allowing them to delegate access to their account."),
		mcp.WithString("client_id", mcp.Required(), mcp.Description("The client id belonging to your application")),
		mcp.WithString("redirect_uri", mcp.Required(), mcp.Description("The redirect uri you have configured for your application")),
		mcp.WithString("response_type", mcp.Required(), mcp.Description("It's recommended to use \"code\" here")),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope")),
		mcp.WithString("state", mcp.Description("Any value included here will be appended to the redirect URI. Use this for CSRF protection.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Get_connectHandler(cfg),
	}
}
