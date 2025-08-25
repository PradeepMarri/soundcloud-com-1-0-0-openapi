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

func Delete_reposts_playlists_playlist_idHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		playlist_idVal, ok := args["playlist_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: playlist_id"), nil
		}
		playlist_id, ok := playlist_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: playlist_id"), nil
		}
		queryParams := make([]string, 0)
		// Handle multiple authentication parameters
		if cfg.BearerToken != "" {
			queryParams = append(queryParams, fmt.Sprintf("secret_token=%s", cfg.BearerToken))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/reposts/playlists/%s%s", cfg.BaseURL, playlist_id, queryString)
		req, err := http.NewRequest("DELETE", url, nil)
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

func CreateDelete_reposts_playlists_playlist_idTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("delete_reposts_playlists_playlist_id",
		mcp.WithDescription("Removes a repost on a playlist as the authenticated user"),
		mcp.WithNumber("playlist_id", mcp.Required(), mcp.Description("SoundCloud playlist id")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Delete_reposts_playlists_playlist_idHandler(cfg),
	}
}
