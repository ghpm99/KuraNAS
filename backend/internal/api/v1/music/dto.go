package music

import (
	"nas-go/api/internal/api/v1/files"
	"nas-go/api/pkg/utils"
	"time"
)

type PlaylistDto struct {
	ID            int       `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	IsSystem      bool      `json:"is_system"`
	IsAuto        bool      `json:"is_auto"`
	IsAIGenerated bool      `json:"is_ai_generated"`
	Kind          string    `json:"kind"`
	SourceKey     string    `json:"source_key"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	TrackCount    int       `json:"track_count"`

	Rules              *PlaylistRules `json:"rules"`
	TotalLengthSeconds float64        `json:"total_length_seconds"`
}

type PlaylistTrackDto struct {
	ID       int           `json:"id"`
	Position int           `json:"position"`
	AddedAt  time.Time     `json:"added_at"`
	File     files.FileDto `json:"file"`
}

type CreatePlaylistRequest struct {
	Name        string         `json:"name" binding:"required"`
	Description string         `json:"description"`
	Rules       *PlaylistRules `json:"rules"`
}

type UpdatePlaylistRequest struct {
	Name        string         `json:"name" binding:"required"`
	Description string         `json:"description"`
	Rules       *PlaylistRules `json:"rules"`
}

type AddTrackRequest struct {
	FileID int `json:"file_id" binding:"required"`
}

type ReorderTrackRequest struct {
	Tracks []ReorderTrackItem `json:"tracks" binding:"required"`
}

type ReorderTrackItem struct {
	FileID   int `json:"file_id"`
	Position int `json:"position"`
}

type PlayerStateDto struct {
	ID              int       `json:"id"`
	ClientID        string    `json:"client_id"`
	PlaylistID      *int      `json:"playlist_id"`
	CurrentFileID   *int      `json:"current_file_id"`
	CurrentPosition float64   `json:"current_position"`
	Volume          float64   `json:"volume"`
	Shuffle         bool      `json:"shuffle"`
	RepeatMode      string    `json:"repeat_mode"`
	IsPlaying       bool      `json:"is_playing"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type UpdatePlayerStateRequest struct {
	PlaylistID      *int    `json:"playlist_id"`
	CurrentFileID   *int    `json:"current_file_id"`
	CurrentPosition float64 `json:"current_position"`
	Volume          float64 `json:"volume"`
	Shuffle         bool    `json:"shuffle"`
	RepeatMode      string  `json:"repeat_mode"`
	IsPlaying       *bool   `json:"is_playing"`
}

func (m *PlayerStateModel) ToDto() PlayerStateDto {
	dto := PlayerStateDto{
		ID:              m.ID,
		ClientID:        m.ClientID,
		CurrentPosition: m.CurrentPosition,
		Volume:          m.Volume,
		Shuffle:         m.Shuffle,
		RepeatMode:      m.RepeatMode,
		IsPlaying:       m.IsPlaying,
		UpdatedAt:       m.UpdatedAt,
	}
	if m.PlaylistID.Valid {
		v := int(m.PlaylistID.Int64)
		dto.PlaylistID = &v
	}
	if m.CurrentFileID.Valid {
		v := int(m.CurrentFileID.Int64)
		dto.CurrentFileID = &v
	}
	return dto
}

func (m *PlaylistModel) ToDto() PlaylistDto {
	return PlaylistDto{
		ID:            m.ID,
		Name:          m.Name,
		Description:   m.Description,
		IsSystem:      m.IsSystem,
		IsAuto:        false,
		IsAIGenerated: m.IsAIGenerated,
		Kind:          m.Kind,
		SourceKey:     "",
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
		TrackCount:    m.TrackCount,

		Rules:              m.Rules,
		TotalLengthSeconds: m.TotalLengthSeconds,
	}
}

func (m *PlaylistTrackModel) ToDto() (PlaylistTrackDto, error) {
	fileModel := files.FileModel{
		ID:              m.FileID,
		Name:            m.FileName,
		Path:            m.FilePath,
		ParentPath:      m.FileParentPath,
		Type:            files.FileType(m.FileType),
		Format:          m.FileFormat,
		Size:            m.FileSize,
		UpdatedAt:       m.FileUpdatedAt,
		CreatedAt:       m.FileCreatedAt,
		DeletedAt:       m.FileDeletedAt,
		LastInteraction: m.LastInteraction,
		LastBackup:      m.LastBackup,
		CheckSum:        m.FileCheckSum,
		Starred:         m.FileStarred,
	}

	fileModel.Metadata = AudioMetadataModel{
		ID:                  m.MetadataID,
		FileId:              m.MetadataFileId,
		Path:                m.MetadataPath,
		Mime:                m.MetadataMime,
		Length:              m.MetadataLength,
		Bitrate:             m.MetadataBitrate,
		SampleRate:          m.MetadataSampleRate,
		Channels:            m.MetadataChannels,
		BitrateMode:         m.MetadataBitrateMode,
		EncoderInfo:         m.MetadataEncoderInfo,
		BitDepth:            m.MetadataBitDepth,
		Title:               m.MetadataTitle,
		Artist:              m.MetadataArtist,
		Album:               m.MetadataAlbum,
		AlbumArtist:         m.MetadataAlbumArtist,
		TrackNumber:         m.MetadataTrackNumber,
		Genre:               m.MetadataGenre,
		Composer:            m.MetadataComposer,
		Year:                m.MetadataYear,
		RecordingDate:       m.MetadataRecordingDate,
		Encoder:             m.MetadataEncoder,
		Publisher:           m.MetadataPublisher,
		OriginalReleaseDate: m.MetadataOriginalReleaseDate,
		OriginalArtist:      m.MetadataOriginalArtist,
		Lyricist:            m.MetadataLyricist,
		Lyrics:              m.MetadataLyrics,
		CreatedAt:           m.MetadataCreatedAt,
	}

	fileDto, err := fileModel.ToDto()
	if err != nil {
		return PlaylistTrackDto{}, err
	}
	fileDto.Metadata = fileModel.Metadata

	return PlaylistTrackDto{
		ID:       m.ID,
		Position: m.Position,
		AddedAt:  m.AddedAt,
		File:     fileDto,
	}, nil
}

// MusicArtistDto is the browse/navigation shape for an artist entry.
type MusicArtistDto struct {
	Artist     string `json:"artist"`
	TrackCount int    `json:"track_count"`
	AlbumCount int    `json:"album_count"`
}

// MusicAlbumDto is the browse/navigation shape for an album entry.
type MusicAlbumDto struct {
	Album      string `json:"album"`
	Artist     string `json:"artist"`
	Year       string `json:"year"`
	TrackCount int    `json:"track_count"`
}

// MusicGenreDto is the browse/navigation shape for a genre entry.
type MusicGenreDto struct {
	Genre      string `json:"genre"`
	TrackCount int    `json:"track_count"`
}

// MusicFolderDto is the browse/navigation shape for a folder entry.
type MusicFolderDto struct {
	Folder     string `json:"folder"`
	TrackCount int    `json:"track_count"`
}

// IMusicMetadata is the API transport shape for audio metadata.
type IMusicMetadata struct {
	ID         int    `json:"id"`
	FileId     int    `json:"file_id"`
	Path       string `json:"path"`
	Format     string `json:"format"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	Album      string `json:"album"`
	Year       int    `json:"year"`
	Genre      string `json:"genre"`
	Track      int    `json:"track"`
	Disc       int    `json:"disc"`
	Duration   int    `json:"duration"`
	Bitrate    int    `json:"bitrate"`
	SampleRate int    `json:"sample_rate"`
	Channels   int    `json:"channels"`
	CreatedAt  string `json:"created_at"`
}

func ParsePlaylistPaginationToDto(pagination *utils.PaginationResponse[PlaylistModel]) utils.PaginationResponse[PlaylistDto] {
	paginationResponse := utils.PaginationResponse[PlaylistDto]{
		Items: []PlaylistDto{},
		Pagination: utils.Pagination{
			Page:     pagination.Pagination.Page,
			PageSize: pagination.Pagination.PageSize,
			HasNext:  pagination.Pagination.HasNext,
			HasPrev:  pagination.Pagination.HasPrev,
		},
	}

	for _, model := range pagination.Items {
		paginationResponse.Items = append(paginationResponse.Items, model.ToDto())
	}

	return paginationResponse
}

func ParseTrackPaginationToDto(pagination *utils.PaginationResponse[PlaylistTrackModel]) (utils.PaginationResponse[PlaylistTrackDto], error) {
	paginationResponse := utils.PaginationResponse[PlaylistTrackDto]{
		Items: []PlaylistTrackDto{},
		Pagination: utils.Pagination{
			Page:     pagination.Pagination.Page,
			PageSize: pagination.Pagination.PageSize,
			HasNext:  pagination.Pagination.HasNext,
			HasPrev:  pagination.Pagination.HasPrev,
		},
	}

	for _, model := range pagination.Items {
		dto, err := model.ToDto()
		if err != nil {
			return paginationResponse, err
		}
		paginationResponse.Items = append(paginationResponse.Items, dto)
	}

	return paginationResponse, nil
}

type MusicQueueEntryDto struct {
	FileID        int     `json:"file_id"`
	Name          string  `json:"name"`
	Path          string  `json:"path"`
	Format        string  `json:"format"`
	Title         string  `json:"title"`
	Artist        string  `json:"artist"`
	Album         string  `json:"album"`
	LengthSeconds float64 `json:"length"`
}

type MusicQueueDto struct {
	Items     []MusicQueueEntryDto `json:"items"`
	Truncated bool                 `json:"truncated"`
}

func (entry MusicQueueEntryModel) ToDto() MusicQueueEntryDto {
	return MusicQueueEntryDto{
		FileID:        entry.FileID,
		Name:          entry.Name,
		Path:          entry.Path,
		Format:        entry.Format,
		Title:         entry.Title,
		Artist:        entry.Artist,
		Album:         entry.Album,
		LengthSeconds: entry.LengthSeconds,
	}
}
