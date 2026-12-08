package video

import (
	"database/sql"
	"time"
)

type ContextType string

const (
	ContextFolder ContextType = "folder"
)

type VideoFileModel struct {
	ID         int
	Name       string
	Path       string
	ParentPath string
	Format     string
	Size       int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Starred    bool

	DurationSeconds sql.NullFloat64
	Width           sql.NullInt64
	Height          sql.NullInt64
	VideoCodec      sql.NullString

	PersistedClassification string
}

type VideoPlaylistModel struct {
	ID             int
	Type           string
	SourcePath     string
	Name           string
	NameKey        sql.NullString
	IsHidden       bool
	IsAuto         bool
	GroupMode      string
	Classification string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	LastPlayedAt   sql.NullTime
	ItemCount      int
	CoverVideoID   sql.NullInt64
}

type VideoPlaylistItemModel struct {
	ID         int
	PlaylistID int
	VideoID    int
	OrderIndex int
	SourceKind string
	Season     sql.NullInt64
	Episode    sql.NullInt64
	Video      VideoFileModel
}

type VideoEpisodeOverrideModel struct {
	VideoID int
	Season  sql.NullInt64
	Episode sql.NullInt64
}

type AutoPlaylistItemForRenumberingModel struct {
	ItemID           int
	VideoID          int
	OrderIndex       int
	Name             string
	AutomaticSeason  sql.NullInt64
	AutomaticEpisode sql.NullInt64
	OverrideSeason   sql.NullInt64
	OverrideEpisode  sql.NullInt64
}

type SeriesPlaylistItemInput struct {
	VideoID int
	Season  sql.NullInt64
	Episode sql.NullInt64
}

type VideoPlaylistOfVideoModel struct {
	ID      int
	Name    string
	NameKey sql.NullString
	Type    string
}

type VideoPlaylistMembershipModel struct {
	PlaylistID int
	VideoID    int
}

type VideoPlaybackStateModel struct {
	ID          int
	ClientID    string
	PlaylistID  sql.NullInt64
	VideoID     sql.NullInt64
	CurrentTime float64
	Duration    float64
	IsPaused    bool
	Completed   bool
	LastUpdate  time.Time
}

type VideoWatchProgressModel struct {
	ClientID        string
	VideoID         int
	PositionSeconds float64
	DurationSeconds float64
	Completed       bool
	UpdatedAt       time.Time
}

type ContinueWatchingModel struct {
	VideoFileModel
	PositionSeconds   float64
	DurationSeconds   float64
	ProgressUpdatedAt time.Time
	SeriesPlaylistID  sql.NullInt64
	SeriesName        sql.NullString
	SeriesSeason      sql.NullInt64
	SeriesEpisode     sql.NullInt64
}

type VideoBehaviorEventModel struct {
	ID         int
	ClientID   string
	VideoID    int
	PlaylistID int
	EventType  string
	Position   float64
	Duration   float64
	WatchedPct float64
	CreatedAt  time.Time
}

// VideoWithMetadataModel extends VideoFileModel with optional video_metadata fields.
type VideoWithMetadataModel struct {
	VideoFileModel
	// Nullable metadata fields (LEFT JOIN)
	MetaDuration             sql.NullString
	MetaWidth                sql.NullInt64
	MetaHeight               sql.NullInt64
	MetaFrameRate            sql.NullFloat64
	MetaCodecName            sql.NullString
	MetaAspectRatio          sql.NullString
	MetaAudioChannels        sql.NullInt64
	MetaAudioCodec           sql.NullString
	MetaAudioSampleRate      sql.NullString
	MetaClassification       sql.NullString
	IsClassificationOverride bool
	// Capture provenance (LEFT JOIN captures), present only for plugin-captured
	// series episodes (title set + episode not null).
	CaptureTitle   sql.NullString
	CaptureSeason  sql.NullInt64
	CaptureEpisode sql.NullInt64
}

// VideoMetadataModel is the video_metadata complement table for a files row.
// Moved from the files core: the video extension owns this table.
type VideoMetadataModel struct {
	ID              int
	FileId          int
	Path            string
	FormatName      string  `json:"format_name"`
	Size            string  `json:"size"`
	Duration        string  `json:"duration"`
	Width           int     `json:"width"`
	Height          int     `json:"height"`
	FrameRate       float64 `json:"frame_rate"`
	NbFrames        int     `json:"nb_frames"`
	BitRate         string  `json:"bit_rate"`
	CodecName       string  `json:"codec_name"`
	CodecLongName   string  `json:"codec_long_name"`
	PixFmt          string  `json:"pix_fmt"`
	Level           int     `json:"level"`
	Profile         string  `json:"profile"`
	AspectRatio     string  `json:"aspect_ratio"`
	AudioCodec      string  `json:"audio_codec"`
	AudioChannels   int     `json:"audio_channels"`
	AudioSampleRate string  `json:"audio_sample_rate"`
	AudioBitRate    string  `json:"audio_bit_rate"`
	CreatedAt       time.Time

	Classification        string
	ClassificationVersion int
}

// VideoWithoutMetadata identifies an active video file that has no
// video_metadata row yet, so it lacks metadata and thumbnail.
type VideoWithoutMetadata struct {
	FileID int
	Path   string
}

type VideoPendingClassification struct {
	MetadataID int
	Name       string
	Path       string
	ParentPath string
	Duration   string
	Height     int
}

type VideoClassificationStateModel struct {
	OverrideClassification  sql.NullString
	AutomaticClassification sql.NullString
}

type VideoEpisodeStateModel struct {
	Name             string
	OverrideSeason   sql.NullInt64
	OverrideEpisode  sql.NullInt64
	AutomaticSeason  sql.NullInt64
	AutomaticEpisode sql.NullInt64
}
