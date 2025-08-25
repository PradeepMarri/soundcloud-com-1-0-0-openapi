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

func Get_playlists_playlist_id_tracksHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		if val, ok := args["secret_token"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("secret_token=%v", val))
		}
		if val, ok := args["access"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("access=%v", val))
		}
		if val, ok := args["linked_partitioning"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("linked_partitioning=%v", val))
		}
		// Handle multiple authentication parameters
		if cfg.BearerToken != "" {
			queryParams = append(queryParams, fmt.Sprintf("secret_token=%s", cfg.BearerToken))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/playlists/%s/tracks%s", cfg.BaseURL, playlist_id, queryString)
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

func CreateGet_playlists_playlist_id_tracksTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_playlists_playlist_id_tracks",
		mcp.WithDescription("Returns tracks under a playlist."),
		mcp.WithNumber("playlist_id", mcp.Required(), mcp.Description("SoundCloud playlist id")),
		mcp.WithString("secret_token", mcp.Description("A secret token to fetch private playlists/tracks")),
		mcp.WithArray("access", mcp.Description("Filters content by level of access the user (logged in or anonymous) has to the track. The result list will include only tracks with the specified access. Include all options if you'd like to see all possible tracks. See `Track#access` schema for more details.\n")),
		mcp.WithBoolean("linked_partitioning", mcp.Description("Returns paginated collection of items (recommended, returning a list without pagination is deprecated and should not be used)")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Get_playlists_playlist_id_tracksHandler(cfg),
	}
}
