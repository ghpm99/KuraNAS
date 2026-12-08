package video

import (
	"database/sql"
	"time"

	"nas-go/api/internal/api/v1/video/playlist"
)

type VideoFileDto struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	ParentPath string `json:"parent_path"`
	Format     string `json:"format"`
	Size       int64  `json:"size"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	Starred    bool   `json:"starred"`

	DurationSeconds *float64 `json:"duration_seconds"`
	Width           *int     `json:"width"`
	Height          *int     `json:"height"`
	VideoCodec      *string  `json:"video_codec"`
}

type VideoPlaylistDto struct {
	ID             int                    `json:"id"`
	Type           string                 `json:"type"`
	SourcePath     string                 `json:"source_path"`
	Name           string                 `json:"name"`
	NameKey        *string                `json:"name_key"`
	IsHidden       bool                   `json:"is_hidden"`
	IsAuto         bool                   `json:"is_auto"`
	GroupMode      string                 `json:"group_mode"`
	Classification string                 `json:"classification"`
	ItemCount      int                    `json:"item_count"`
	CoverVideoID   *int                   `json:"cover_video_id"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	LastPlayedAt   *time.Time             `json:"last_played_at"`
	Items          []VideoPlaylistItemDto `json:"items"`
}

type PlaylistSeasonDto struct {
	Season       int `json:"season"`
	EpisodeCount int `json:"episode_count"`
	WatchedCount int `json:"watched_count"`
}

type PlaylistResumeDto struct {
	VideoID         int     `json:"video_id"`
	Season          *int    `json:"season"`
	Episode         *int    `json:"episode"`
	PositionSeconds float64 `json:"position_seconds"`
	Mode            string  `json:"mode"`
}

type VideoPlaylistHeaderDto struct {
	VideoPlaylistDto
	Seasons []PlaylistSeasonDto `json:"seasons"`
	Resume  *PlaylistResumeDto  `json:"resume"`
}

type VideoPlaylistItemDto struct {
	ID          int          `json:"id"`
	OrderIndex  int          `json:"order_index"`
	SourceKind  string       `json:"source_kind"`
	Video       VideoFileDto `json:"video"`
	Status      string       `json:"status"`
	ProgressPct float64      `json:"progress_pct"`
	Season      *int         `json:"season"`
	Episode     *int         `json:"episode"`
}

type VideoPlaylistOfVideoDto struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	NameKey *string `json:"name_key"`
	Type    string  `json:"type"`
}

type VideoPlaylistMembershipDto struct {
	PlaylistID int `json:"playlist_id"`
	VideoID    int `json:"video_id"`
}

type VideoPlaybackStateDto struct {
	ID          int       `json:"id"`
	ClientID    string    `json:"client_id"`
	PlaylistID  *int      `json:"playlist_id"`
	VideoID     *int      `json:"video_id"`
	CurrentTime float64   `json:"current_time"`
	Duration    float64   `json:"duration"`
	IsPaused    bool      `json:"is_paused"`
	Completed   bool      `json:"completed"`
	LastUpdate  time.Time `json:"last_update"`
}

type PlaybackSessionDto struct {
	Playlist      VideoPlaylistDto      `json:"playlist"`
	PlaybackState VideoPlaybackStateDto `json:"playback_state"`
}

type VideoCatalogItemDto struct {
	Video       VideoFileDto `json:"video"`
	Status      string       `json:"status"`
	ProgressPct float64      `json:"progress_pct"`
}

type ContinueWatchingItemDto struct {
	Video           VideoFileDto `json:"video"`
	PositionSeconds float64      `json:"position_seconds"`
	DurationSeconds float64      `json:"duration_seconds"`
	UpdatedAt       string       `json:"updated_at"`
	PlaylistID      *int         `json:"playlist_id"`
	SeriesName      *string      `json:"series_name"`
	Season          *int         `json:"season"`
	Episode         *int         `json:"episode"`
}

func nullInt64ToIntPointer(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	converted := int(value.Int64)
	return &converted
}

func (m *ContinueWatchingModel) ToDto() ContinueWatchingItemDto {
	var seriesName *string
	if m.SeriesName.Valid {
		seriesName = &m.SeriesName.String
	}
	return ContinueWatchingItemDto{
		PlaylistID:      nullInt64ToIntPointer(m.SeriesPlaylistID),
		SeriesName:      seriesName,
		Season:          nullInt64ToIntPointer(m.SeriesSeason),
		Episode:         nullInt64ToIntPointer(m.SeriesEpisode),
		Video:           m.VideoFileModel.ToDto(),
		PositionSeconds: m.PositionSeconds,
		DurationSeconds: m.DurationSeconds,
		UpdatedAt:       m.ProgressUpdatedAt.Format(time.RFC3339),
	}
}

type VideoCatalogSectionDto struct {
	Key         string                `json:"key"`
	Title       string                `json:"title"`
	Description string                `json:"description,omitempty"`
	Items       []VideoCatalogItemDto `json:"items"`
}

type VideoHomeCatalogDto struct {
	Sections []VideoCatalogSectionDto `json:"sections"`
}

type StartPlaybackRequest struct {
	VideoID    int  `json:"video_id" binding:"required"`
	PlaylistID *int `json:"playlist_id"`
}

type UpdatePlaybackStateRequest struct {
	PlaylistID  *int     `json:"playlist_id"`
	VideoID     *int     `json:"video_id"`
	CurrentTime *float64 `json:"current_time"`
	Duration    *float64 `json:"duration"`
	IsPaused    *bool    `json:"is_paused"`
	Completed   *bool    `json:"completed"`
}

type SetVideoWatchedRequest struct {
	Watched *bool `json:"watched" binding:"required"`
}

type SetPlaylistWatchedRequest struct {
	Watched *bool `json:"watched" binding:"required"`
	Season  *int  `json:"season" binding:"omitempty,min=0"`
}

type SetPlaylistHiddenRequest struct {
	Hidden bool `json:"hidden"`
}

type AddPlaylistVideoRequest struct {
	VideoID int `json:"video_id" binding:"required"`
}

type CreateCustomPlaylistRequest struct {
	Name    string `json:"name"`
	VideoID *int   `json:"video_id,omitempty"`
}

type UpdatePlaylistRequest struct {
	Name string `json:"name" binding:"required"`
}

type ReorderPlaylistItemRequest struct {
	VideoID    int `json:"video_id" binding:"required"`
	OrderIndex int `json:"order_index" binding:"min=0"`
}

type ReorderPlaylistRequest struct {
	Items []ReorderPlaylistItemRequest `json:"items" binding:"required"`
}

type TrackBehaviorEventRequest struct {
	VideoID    int     `json:"video_id" binding:"required"`
	PlaylistID *int    `json:"playlist_id"`
	EventType  string  `json:"event_type" binding:"required"`
	Position   float64 `json:"position"`
	Duration   float64 `json:"duration"`
}

func (m *VideoFileModel) ToDto() VideoFileDto {
	return VideoFileDto{
		ID:         m.ID,
		Name:       m.Name,
		Path:       m.Path,
		ParentPath: m.ParentPath,
		Format:     m.Format,
		Size:       m.Size,
		CreatedAt:  m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  m.UpdatedAt.Format(time.RFC3339),
		Starred:    m.Starred,

		DurationSeconds: nullableFloat(m.DurationSeconds),
		Width:           nullableInt(m.Width),
		Height:          nullableInt(m.Height),
		VideoCodec:      nullableString(m.VideoCodec),
	}
}

func (m *VideoPlaylistModel) ToDto(items []VideoPlaylistItemDto) VideoPlaylistDto {
	dto := VideoPlaylistDto{
		ID:             m.ID,
		Type:           m.Type,
		SourcePath:     m.SourcePath,
		Name:           playlist.ResolveDisplayName(m.Name, m.NameKey),
		NameKey:        nullableString(m.NameKey),
		IsHidden:       m.IsHidden,
		IsAuto:         m.IsAuto,
		GroupMode:      m.GroupMode,
		Classification: m.Classification,
		ItemCount:      m.ItemCount,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
		Items:          items,
	}
	if m.LastPlayedAt.Valid {
		t := m.LastPlayedAt.Time
		dto.LastPlayedAt = &t
	}
	if m.CoverVideoID.Valid {
		v := int(m.CoverVideoID.Int64)
		dto.CoverVideoID = &v
	}
	return dto
}

func (m *VideoPlaylistItemModel) ToDto(status string, progressPct float64) VideoPlaylistItemDto {
	return VideoPlaylistItemDto{
		ID:          m.ID,
		OrderIndex:  m.OrderIndex,
		SourceKind:  m.SourceKind,
		Video:       m.Video.ToDto(),
		Status:      status,
		ProgressPct: progressPct,
		Season:      nullableInt(m.Season),
		Episode:     nullableInt(m.Episode),
	}
}

func (m *VideoPlaybackStateModel) ToDto() VideoPlaybackStateDto {
	dto := VideoPlaybackStateDto{
		ID:          m.ID,
		ClientID:    m.ClientID,
		CurrentTime: m.CurrentTime,
		Duration:    m.Duration,
		IsPaused:    m.IsPaused,
		Completed:   m.Completed,
		LastUpdate:  m.LastUpdate,
	}
	if m.PlaylistID.Valid {
		v := int(m.PlaylistID.Int64)
		dto.PlaylistID = &v
	}
	if m.VideoID.Valid {
		v := int(m.VideoID.Int64)
		dto.VideoID = &v
	}
	return dto
}

type SetVideoClassificationRequest struct {
	Classification *string `json:"classification"`
}

type SetVideoEpisodeRequest struct {
	Season  *int `json:"season"`
	Episode *int `json:"episode"`
}

type VideoClassificationDto struct {
	FileID         int    `json:"file_id"`
	Classification string `json:"classification"`
	IsOverride     bool   `json:"is_override"`
}

type VideoEpisodeDto struct {
	FileID  int  `json:"file_id"`
	Season  *int `json:"season"`
	Episode *int `json:"episode"`
}
