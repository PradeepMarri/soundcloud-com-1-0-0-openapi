package main

import (
	"github.com/soundcloud-public-api-specification/mcp-server/config"
	"github.com/soundcloud-public-api-specification/mcp-server/models"
	tools_me "github.com/soundcloud-public-api-specification/mcp-server/tools/me"
	tools_tracks "github.com/soundcloud-public-api-specification/mcp-server/tools/tracks"
	tools_users "github.com/soundcloud-public-api-specification/mcp-server/tools/users"
	tools_playlists "github.com/soundcloud-public-api-specification/mcp-server/tools/playlists"
	tools_search "github.com/soundcloud-public-api-specification/mcp-server/tools/search"
	tools_reposts "github.com/soundcloud-public-api-specification/mcp-server/tools/reposts"
	tools_miscellaneous "github.com/soundcloud-public-api-specification/mcp-server/tools/miscellaneous"
	tools_likes "github.com/soundcloud-public-api-specification/mcp-server/tools/likes"
	tools_oauth "github.com/soundcloud-public-api-specification/mcp-server/tools/oauth"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_me.CreateGet_me_connectionsTool(cfg),
		tools_tracks.CreateDelete_tracks_track_idTool(cfg),
		tools_tracks.CreateGet_tracks_track_idTool(cfg),
		tools_tracks.CreatePut_tracks_track_idTool(cfg),
		tools_me.CreateGet_me_playlistsTool(cfg),
		tools_users.CreateGet_users_user_id_followingsTool(cfg),
		tools_tracks.CreateGet_tracks_track_id_repostersTool(cfg),
		tools_users.CreateGet_users_user_id_tracksTool(cfg),
		tools_me.CreateGet_me_activities_all_ownTool(cfg),
		tools_playlists.CreateGet_playlists_playlist_id_repostersTool(cfg),
		tools_me.CreateGet_me_playlists_playlist_idTool(cfg),
		tools_me.CreateGet_me_followingsTool(cfg),
		tools_users.CreateGet_users_user_id_favoritesTool(cfg),
		tools_users.CreateGet_users_user_id_likes_tracksTool(cfg),
		tools_search.CreateGet_usersTool(cfg),
		tools_reposts.CreateDelete_reposts_tracks_track_idTool(cfg),
		tools_reposts.CreatePost_reposts_tracks_track_idTool(cfg),
		tools_miscellaneous.CreateGet_resolveTool(cfg),
		tools_tracks.CreateGet_tracks_track_id_commentsTool(cfg),
		tools_tracks.CreatePost_tracks_track_id_commentsTool(cfg),
		tools_likes.CreateDelete_likes_playlists_playlist_idTool(cfg),
		tools_likes.CreatePost_likes_playlists_playlist_idTool(cfg),
		tools_tracks.CreateGet_tracks_track_id_relatedTool(cfg),
		tools_tracks.CreateGet_tracks_track_id_streamsTool(cfg),
		tools_users.CreateGet_users_user_id_commentsTool(cfg),
		tools_users.CreateGet_users_user_id_followings_following_idTool(cfg),
		tools_me.CreateGet_me_followings_tracksTool(cfg),
		tools_playlists.CreateGet_playlists_playlist_idTool(cfg),
		tools_playlists.CreatePut_playlists_playlist_idTool(cfg),
		tools_playlists.CreateDelete_playlists_playlist_idTool(cfg),
		tools_me.CreateGet_meTool(cfg),
		tools_me.CreateGet_me_followers_follower_idTool(cfg),
		tools_oauth.CreateGet_connectTool(cfg),
		tools_me.CreateDelete_me_followings_user_idTool(cfg),
		tools_me.CreateGet_me_followings_user_idTool(cfg),
		tools_me.CreatePut_me_followings_user_idTool(cfg),
		tools_reposts.CreatePost_reposts_playlists_playlist_idTool(cfg),
		tools_reposts.CreateDelete_reposts_playlists_playlist_idTool(cfg),
		tools_users.CreateGet_users_user_idTool(cfg),
		tools_users.CreateGet_users_user_id_followersTool(cfg),
		tools_me.CreateGet_me_tracksTool(cfg),
		tools_search.CreateGet_tracksTool(cfg),
		tools_users.CreateGet_users_user_id_playlistsTool(cfg),
		tools_me.CreateGet_me_followersTool(cfg),
		tools_playlists.CreateGet_playlists_playlist_id_tracksTool(cfg),
		tools_me.CreateGet_me_favorites_idsTool(cfg),
		tools_me.CreateGet_me_connections_connection_idTool(cfg),
		tools_tracks.CreateGet_tracks_track_id_favoritersTool(cfg),
		tools_me.CreateGet_me_tracks_track_idTool(cfg),
		tools_me.CreateGet_me_activitiesTool(cfg),
		tools_users.CreateGet_users_user_id_web_profilesTool(cfg),
		tools_likes.CreatePost_likes_tracks_track_idTool(cfg),
		tools_likes.CreateDelete_likes_tracks_track_idTool(cfg),
		tools_search.CreateGet_playlistsTool(cfg),
		tools_playlists.CreatePost_playlistsTool(cfg),
		tools_me.CreateGet_me_likes_tracksTool(cfg),
		tools_me.CreateGet_me_activities_tracksTool(cfg),
	}
}
