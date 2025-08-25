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

func Get_tracksHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["q"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("q=%v", val))
		}
		if val, ok := args["ids"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("ids=%v", val))
		}
		if val, ok := args["genres"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("genres=%v", val))
		}
		if val, ok := args["tags"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("tags=%v", val))
		}
		if val, ok := args["bpm"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("bpm=%v", val))
		}
		if val, ok := args["duration"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("duration=%v", val))
		}
		if val, ok := args["created_at"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("created_at=%v", val))
		}
		if val, ok := args["access"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("access=%v", val))
		}
		if val, ok := args["limit"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("limit=%v", val))
		}
		if val, ok := args["offset"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("offset=%v", val))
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
		url := fmt.Sprintf("%s/tracks%s", cfg.BaseURL, queryString)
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

func CreateGet_tracksTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_tracks",
		mcp.WithDescription("Performs a track search based on a query"),
		mcp.WithString("q", mcp.Required(), mcp.Description("search")),
		mcp.WithString("ids", mcp.Description("A comma separated list of track ids to filter on")),
		mcp.WithString("genres", mcp.Description("A comma separated list of genres")),
		mcp.WithString("tags", mcp.Description("A comma separated list of tags")),
		mcp.WithObject("bpm", mcp.Description("Return tracks with a specified bpm[from], bpm[to]")),
		mcp.WithObject("duration", mcp.Description("Return tracks within a specified duration range")),
		mcp.WithObject("created_at", mcp.Description("(yyyy-mm-dd hh:mm:ss) return tracks created within the specified dates")),
		mcp.WithArray("access", mcp.Description("Filters content by level of access the user (logged in or anonymous) has to the track. The result list will include only tracks with the specified access. Include all options if you'd like to see all possible tracks. See `Track#access` schema for more details.\n")),
		mcp.WithNumber("limit", mcp.Description("Number of results to return in the collection.")),
		mcp.WithNumber("offset", mcp.Description("Offset of first result. Deprecated, use `linked_partitioning` instead.")),
		mcp.WithBoolean("linked_partitioning", mcp.Description("Returns paginated collection of items (recommended, returning a list without pagination is deprecated and should not be used)")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Get_tracksHandler(cfg),
	}
}
