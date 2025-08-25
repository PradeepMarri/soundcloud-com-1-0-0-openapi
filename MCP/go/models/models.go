package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// CreateUpdatePlaylistRequest represents the CreateUpdatePlaylistRequest schema from the OpenAPI specification
type CreateUpdatePlaylistRequest struct {
	Playlist map[string]interface{} `json:"playlist,omitempty"`
}

// Playlist represents the Playlist schema from the OpenAPI specification
type Playlist struct {
	Last_modified string `json:"last_modified,omitempty"` // Last modified timestamp.
	Artwork_url string `json:"artwork_url,omitempty"` // URL to a JPEG image.
	Release string `json:"release,omitempty"` // Release.
	Kind string `json:"kind,omitempty"` // Type of Soundcloud object (playlist).
	Tracks_uri string `json:"tracks_uri,omitempty"` // tracks URI.
	Created_at string `json:"created_at,omitempty"` // Created timestamp.
	Id int `json:"id,omitempty"` // Playlist identifier.
	Genre string `json:"genre,omitempty"` // Playlist genre.
	Embeddable_by string `json:"embeddable_by,omitempty"` // Embeddable by.
	Title string `json:"title,omitempty"` // Playlist title.
	User MetaUser `json:"user,omitempty"` // SoundCloud User object.
	Purchase_title string `json:"purchase_title,omitempty"` // Purchase title.
	License string `json:"license,omitempty"` // License.
	Label_name string `json:"label_name,omitempty"` // Label name.
	Permalink string `json:"permalink,omitempty"` // Playlist permalink.
	Release_day int `json:"release_day,omitempty"` // Day of release.
	Purchase_url string `json:"purchase_url,omitempty"` // Purchase URL.
	Description string `json:"description,omitempty"` // Playlist description.
	Track_count int `json:"track_count,omitempty"` // Count of tracks.
	Downloadable bool `json:"downloadable,omitempty"` // is downloadable.
	Streamable bool `json:"streamable,omitempty"` // Is streamable.
	Sharing string `json:"sharing,omitempty"` // Type of sharing (private/public).
	Uri string `json:"uri,omitempty"` // Playlist URI.
	Release_month int `json:"release_month,omitempty"` // Month of release.
	Label_id int `json:"label_id,omitempty"` // Label user identifier.
	Likes_count int `json:"likes_count,omitempty"` // Count of playlist likes.
	Release_year int `json:"release_year,omitempty"` // Year of release.
	Duration int `json:"duration,omitempty"` // Playlist duration.
	TypeField string `json:"type,omitempty"` // Playlist type.
	Tag_list string `json:"tag_list,omitempty"` // Tags.
	Tags string `json:"tags,omitempty"` // Tags.
	User_id int `json:"user_id,omitempty"` // User identifier.
	Ean string `json:"ean,omitempty"` // European Article Number.
	Tracks []Track `json:"tracks,omitempty"` // List of tracks.
	Playlist_type string `json:"playlist_type,omitempty"` // Type of playlist.
	Permalink_url string `json:"permalink_url,omitempty"` // Playlist permalink URL.
	Label MetaUser `json:"label,omitempty"` // SoundCloud User object.
}

// Playlists represents the Playlists schema from the OpenAPI specification
type Playlists struct {
	Collection []Playlist `json:"collection,omitempty"`
	Next_href string `json:"next_href,omitempty"`
}

// TrackDataRequest represents the TrackDataRequest schema from the OpenAPI specification
type TrackDataRequest struct {
	Track_label_name string `json:"track[label_name],omitempty"`
	Track_streamable bool `json:"track[streamable],omitempty"`
	Track_downloadable bool `json:"track[downloadable],omitempty"`
	Track_release string `json:"track[release],omitempty"`
	Track_title string `json:"track[title],omitempty"`
	Track_artwork_data string `json:"track[artwork_data],omitempty"`
	Track_asset_data string `json:"track[asset_data],omitempty"`
	Track_commentable bool `json:"track[commentable],omitempty"`
	Track_embeddable_by string `json:"track[embeddable_by],omitempty"` // who can embed this track "all", "me", or "none"
	Track_purchase_url string `json:"track[purchase_url],omitempty"`
	Track_description string `json:"track[description],omitempty"`
	Track_permalink string `json:"track[permalink],omitempty"`
	Track_release_date string `json:"track[release_date],omitempty"` // string, formatted as yyyy-mm-dd, representing release date
	Track_tag_list string `json:"track[tag_list],omitempty"` // The tag_list property contains a list of tags separated by spaces. Multiword tags are quoted in double quotes. We also support machine tags that follow the pattern NAMESPACE:KEY=VALUE. For example: geo:lat=43.555 camel:size=medium “machine:tag=with space” Machine tags are not revealed to the user on the track pages.
	Track_isrc string `json:"track[isrc],omitempty"`
	Track_license string `json:"track[license],omitempty"` // Possible values: no-rights-reserved, all-rights-reserved, cc-by, cc-by-nc, cc-by-nd, cc-by-sa, cc-by-nc-nd, cc-by-nc-sa
	Track_sharing string `json:"track[sharing],omitempty"`
	Track_genre string `json:"track[genre],omitempty"`
}

// Users represents the Users schema from the OpenAPI specification
type Users struct {
	Collection []User `json:"collection,omitempty"`
	Next_href string `json:"next_href,omitempty"`
}

// Error represents the Error schema from the OpenAPI specification
type Error struct {
	Code int `json:"code,omitempty"`
	ErrorField string `json:"error,omitempty"`
	Errors []interface{} `json:"errors,omitempty"`
	Link string `json:"link,omitempty"`
	Message string `json:"message,omitempty"`
	Status string `json:"status,omitempty"`
}

// Found represents the Found schema from the OpenAPI specification
type Found struct {
	Location string `json:"location,omitempty"` // Location URL of the resource.
	Status string `json:"status,omitempty"` // Status code.
}

// TrackMetadataRequest represents the TrackMetadataRequest schema from the OpenAPI specification
type TrackMetadataRequest struct {
	Track map[string]interface{} `json:"track,omitempty"`
}

// AuthorizationCode represents the AuthorizationCode schema from the OpenAPI specification
type AuthorizationCode struct {
	Grant_type string `json:"grant_type,omitempty"`
	Redirect_uri string `json:"redirect_uri,omitempty"` // Redirect URI
	Authorization_code string `json:"authorization_code,omitempty"` // Authorization code
	Client_id string `json:"client_id,omitempty"` // Client ID
	Client_secret string `json:"client_secret,omitempty"` // Client secret
}

// Activities represents the Activities schema from the OpenAPI specification
type Activities struct {
	Collection []map[string]interface{} `json:"collection,omitempty"`
	Future_href string `json:"future_href,omitempty"`
	Next_href string `json:"next_href,omitempty"`
}

// Comments represents the Comments schema from the OpenAPI specification
type Comments struct {
	Collection []Comment `json:"collection,omitempty"`
	Next_href string `json:"next_href,omitempty"`
}

// User represents the User schema from the OpenAPI specification
type User struct {
	Discogs_name string `json:"discogs_name,omitempty"` // discogs name
	Plan string `json:"plan,omitempty"` // subscription plan of the user
	Username string `json:"username,omitempty"` // username
	Reposts_count int `json:"reposts_count,omitempty"` // number of reposts from user
	Permalink_url string `json:"permalink_url,omitempty"` // URL to the SoundCloud.com page
	Track_count int `json:"track_count,omitempty"` // number of public tracks
	Country string `json:"country,omitempty"` // country
	Subscriptions interface{} `json:"subscriptions,omitempty"` // a list subscriptions associated with the user
	Uri string `json:"uri,omitempty"` // API resource URL
	Created_at string `json:"created_at,omitempty"` // profile creation datetime
	First_name string `json:"first_name,omitempty"` // first name
	Id int `json:"id,omitempty"` // unique identifier
	Website string `json:"website,omitempty"` // a URL to the website
	Website_title string `json:"website_title,omitempty"` // a custom title for the website
	Avatar_url string `json:"avatar_url,omitempty"` // URL to a JPEG image
	Last_modified string `json:"last_modified,omitempty"` // last modified datetime
	City string `json:"city,omitempty"` // city
	Myspace_name string `json:"myspace_name,omitempty"` // myspace name
	Permalink string `json:"permalink,omitempty"` // permalink of the resource
	Playlist_count int `json:"playlist_count,omitempty"` // number of public playlists
	Followings_count int `json:"followings_count,omitempty"` // number of followed users
	Kind string `json:"kind,omitempty"` // kind of resource
	Description string `json:"description,omitempty"` // description
	Last_name string `json:"last_name,omitempty"` // last name
	Public_favorites_count int `json:"public_favorites_count,omitempty"` // number of favorited public tracks
	Followers_count int `json:"followers_count,omitempty"` // number of followers
	Full_name string `json:"full_name,omitempty"` // first and last name
}

// Tracks represents the Tracks schema from the OpenAPI specification
type Tracks struct {
	Next_href string `json:"next_href,omitempty"`
	Collection []Track `json:"collection,omitempty"`
}

// Password represents the Password schema from the OpenAPI specification
type Password struct {
	Grant_type string `json:"grant_type,omitempty"`
	Password string `json:"password,omitempty"` // User password
	Redirect_uri string `json:"redirect_uri,omitempty"` // Redirect URI
	User_name string `json:"user_name,omitempty"` // User name
	Client_id string `json:"client_id,omitempty"` // Client ID
	Client_secret string `json:"client_secret,omitempty"` // Client secret
}

// Connection represents the Connection schema from the OpenAPI specification
type Connection struct {
	Created_at string `json:"created_at,omitempty"` // Created timestamp.
	Post_publish bool `json:"post_publish,omitempty"`
	Service string `json:"service,omitempty"` // Service.
	Display_name string `json:"display_name,omitempty"` // Full Name.
	Id int `json:"id,omitempty"` // Unique identifier
	Post_favorite bool `json:"post_favorite,omitempty"`
	Uri string `json:"uri,omitempty"` // The external link URI.
	Kind string `json:"kind,omitempty"` // Kind of resource.
	TypeField string `json:"type,omitempty"` // Type.
}

// Streams represents the Streams schema from the OpenAPI specification
type Streams struct {
	Hls_mp3_128_url string `json:"hls_mp3_128_url,omitempty"`
	Hls_opus_64_url string `json:"hls_opus_64_url,omitempty"`
	Http_mp3_128_url string `json:"http_mp3_128_url,omitempty"`
	Preview_mp3_128_url string `json:"preview_mp3_128_url,omitempty"`
}

// CompleteUser represents the CompleteUser schema from the OpenAPI specification
type CompleteUser struct {
	Discogs_name string `json:"discogs_name,omitempty"` // discogs name.
	Playlist_count int `json:"playlist_count,omitempty"` // number of public playlists.
	Kind string `json:"kind,omitempty"` // kind of resource.
	Followings_count int `json:"followings_count,omitempty"` // number of followed users.
	Public_favorites_count int `json:"public_favorites_count,omitempty"` // number of favorited public tracks
	Plan string `json:"plan,omitempty"` // subscription plan of the user.
	Description string `json:"description,omitempty"` // description.
	Myspace_name string `json:"myspace_name,omitempty"` // myspace name
	Permalink_url string `json:"permalink_url,omitempty"` // URL to the SoundCloud.com page.
	Private_tracks_count int `json:"private_tracks_count,omitempty"` // number of private tracks.
	Avatar_url string `json:"avatar_url,omitempty"` // URL to a JPEG image.
	Last_name string `json:"last_name,omitempty"` // last name.
	Website string `json:"website,omitempty"` // a URL to the website.
	Permalink string `json:"permalink,omitempty"` // permalink of the resource.
	Quota map[string]interface{} `json:"quota,omitempty"` // user's upload quota
	Country string `json:"country,omitempty"` // country.
	Subscriptions interface{} `json:"subscriptions,omitempty"` // a list subscriptions associated with the user
	Id int `json:"id,omitempty"` // unique identifier
	Uri string `json:"uri,omitempty"` // API resource URL.
	Locale string `json:"locale,omitempty"` // locale.
	Primary_email_confirmed bool `json:"primary_email_confirmed,omitempty"` // boolean if email is confirmed.
	Reposts_count int `json:"reposts_count,omitempty"` // number of reposts from user
	Username string `json:"username,omitempty"` // username
	Website_title string `json:"website_title,omitempty"` // a custom title for the website.
	Last_modified string `json:"last_modified,omitempty"` // last modified timestamp.
	City string `json:"city,omitempty"` // city.
	First_name string `json:"first_name,omitempty"` // first name.
	Full_name string `json:"full_name,omitempty"` // first and last name.
	Followers_count int `json:"followers_count,omitempty"` // number of followers.
	Track_count int `json:"track_count,omitempty"` // number of public tracks.
	Private_playlists_count int `json:"private_playlists_count,omitempty"` // number of private playlists.
}

// MetaUsers represents the MetaUsers schema from the OpenAPI specification
type MetaUsers struct {
	Collection []MetaUser `json:"collection,omitempty"`
	Next_href string `json:"next_href,omitempty"`
}

// Track represents the Track schema from the OpenAPI specification
type Track struct {
	Release_month int `json:"release_month,omitempty"` // Month of release.
	Available_country_codes string `json:"available_country_codes,omitempty"` // List of countries where track is available.
	Purchase_title string `json:"purchase_title,omitempty"` // Purchase title.
	Artwork_url string `json:"artwork_url,omitempty"` // URL to a JPEG image.
	Favoritings_count int `json:"favoritings_count,omitempty"` // Number of favoritings.
	Playback_count int `json:"playback_count,omitempty"` // Number of plays.
	Release_day int `json:"release_day,omitempty"` // Day of release.
	Uri string `json:"uri,omitempty"` // Track URI.
	Embeddable_by string `json:"embeddable_by,omitempty"` // Embeddable by.
	Sharing string `json:"sharing,omitempty"` // Type of sharing (public/private).
	Id int `json:"id,omitempty"` // Track identifier.
	Bpm int `json:"bpm,omitempty"` // Tempo.
	Downloadable string `json:"downloadable,omitempty"` // Is downloadable.
	Release string `json:"release,omitempty"` // Release.
	Purchase_url string `json:"purchase_url,omitempty"` // Purchase URL.
	Release_year int `json:"release_year,omitempty"` // Year of release.
	Download_count int `json:"download_count,omitempty"` // NUmber of downloads.
	Waveform_url string `json:"waveform_url,omitempty"` // Waveform URL.
	User_favorite bool `json:"user_favorite,omitempty"` // Is user's favourite.
	Commentable bool `json:"commentable,omitempty"` // Is commentable.
	Tag_list string `json:"tag_list,omitempty"` // Tags.
	User_playback_count int `json:"user_playback_count,omitempty"` // Number of plays by a user.
	Key_signature string `json:"key_signature,omitempty"` // Key signature.
	Comment_count int `json:"comment_count,omitempty"` // Number of comments.
	Download_url string `json:"download_url,omitempty"` // URL to download a track.
	Isrc string `json:"isrc,omitempty"` // ISRC code.
	Secret_uri string `json:"secret_uri,omitempty"` // Secret URL.
	User MetaUser `json:"user,omitempty"` // SoundCloud User object.
	Access string `json:"access,omitempty"` // Level of access the user (logged in or anonymous) has to the track. * `playable` - user is allowed to listen to a full track. * `preview` - user is allowed to preview a track, meaning a snippet is available * `blocked` - user can only see the metadata of a track, no streaming is possible
	Created_at string `json:"created_at,omitempty"` // Created timestamp.
	Permalink_url string `json:"permalink_url,omitempty"` // Permalink URL.
	Label_name string `json:"label_name,omitempty"` // Label user name.
	Stream_url string `json:"stream_url,omitempty"` // URL to stream.
	Duration int `json:"duration,omitempty"` // Track duration.
	Reposts_count int `json:"reposts_count,omitempty"` // Number of reposts.
	Streamable bool `json:"streamable,omitempty"` // Is streamable.
	Description string `json:"description,omitempty"` // Track description.
	Genre string `json:"genre,omitempty"` // Genre
	Title string `json:"title,omitempty"` // Track title.
	License string `json:"license,omitempty"` // License
	Kind string `json:"kind,omitempty"` // Type of object (track).
}

// Comment represents the Comment schema from the OpenAPI specification
type Comment struct {
	Body string `json:"body,omitempty"` // Comment body.
	Created_at string `json:"created_at,omitempty"` // Created timestamp.
	Track_id int `json:"track_id,omitempty"` // Track's identifier.
	Id int `json:"id,omitempty"` // Identifier.
	Timestamp string `json:"timestamp,omitempty"` // Timestamp.
	Kind string `json:"kind,omitempty"` // Kind (comment).
	Uri string `json:"uri,omitempty"` // Comment's URL.
	User map[string]interface{} `json:"user,omitempty"` // SoundCloud User object
	User_id int `json:"user_id,omitempty"` // User's identifier.
}

// MetaUser represents the MetaUser schema from the OpenAPI specification
type MetaUser struct {
	Kind string `json:"kind,omitempty"` // kind of resource
	Permalink string `json:"permalink,omitempty"` // permalink of the resource
	Username string `json:"username,omitempty"` // username
	Created_at string `json:"created_at,omitempty"` // profile creation datetime
	Id int `json:"id,omitempty"` // unique identifier
	Uri string `json:"uri,omitempty"` // API resource URL
	Last_modified string `json:"last_modified,omitempty"` // last modified datetime
	Permalink_url string `json:"permalink_url,omitempty"` // URL to the SoundCloud.com page
	Avatar_url string `json:"avatar_url,omitempty"` // URL to a JPEG image
}

// RefreshToken represents the RefreshToken schema from the OpenAPI specification
type RefreshToken struct {
	Client_secret string `json:"client_secret,omitempty"` // Client secret
	Grant_type string `json:"grant_type,omitempty"`
	Redirect_uri string `json:"redirect_uri,omitempty"` // Redirect URI
	Refresh_token string `json:"refresh_token,omitempty"` // Refresh token
	Client_id string `json:"client_id,omitempty"` // Client ID
}

// TooManyRequests represents the TooManyRequests schema from the OpenAPI specification
type TooManyRequests struct {
	Errors []interface{} `json:"errors,omitempty"`
	Link string `json:"link,omitempty"`
	Message string `json:"message,omitempty"`
	Status string `json:"status,omitempty"`
	Code int `json:"code,omitempty"`
	ErrorField string `json:"error,omitempty"`
	Spam_warning_urn string `json:"spam_warning_urn,omitempty"`
}
