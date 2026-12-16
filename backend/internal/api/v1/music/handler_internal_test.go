package music

import (
	"context"
	"errors"
	"nas-go/api/internal/api/v1/files"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nas-go/api/pkg/logger"
	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type musicRecentServiceMock struct{}

func (m *musicRecentServiceMock) RegisterAccess(ip string, fileID int) error { return nil }
func (m *musicRecentServiceMock) GetRecentFiles(page int, pageSize int) ([]files.RecentFileDto, error) {
	return nil, nil
}
func (m *musicRecentServiceMock) DeleteRecentFile(ip string, fileID int) error { return nil }
func (m *musicRecentServiceMock) GetRecentAccessByFileID(fileID int) ([]files.RecentFileDto, error) {
	return nil, nil
}

type musicHandlerServiceMock struct{}

func (m *musicHandlerServiceMock) GetPlaylists(page int, pageSize int, nameSearch string) (utils.PaginationResponse[PlaylistDto], error) {
	return utils.PaginationResponse[PlaylistDto]{Items: []PlaylistDto{{ID: 1, Name: "p"}}}, nil
}
func (m *musicHandlerServiceMock) GetAutomaticPlaylists(clientID string) ([]PlaylistDto, error) {
	return []PlaylistDto{{ID: AutoPlaylistFavoritesID, Name: "favorites", IsAuto: true}}, nil
}
func (m *musicHandlerServiceMock) GetPlaylistByID(id int) (PlaylistDto, error) {
	if id == 404 {
		return PlaylistDto{}, errors.New("missing")
	}
	return PlaylistDto{ID: id, Name: "p"}, nil
}
func (m *musicHandlerServiceMock) CreatePlaylist(req CreatePlaylistRequest) (PlaylistDto, error) {
	return PlaylistDto{ID: 1, Name: req.Name}, nil
}
func (m *musicHandlerServiceMock) UpdatePlaylist(id int, req UpdatePlaylistRequest) (PlaylistDto, error) {
	return PlaylistDto{ID: id, Name: req.Name}, nil
}
func (m *musicHandlerServiceMock) DeletePlaylist(id int) error { return nil }
func (m *musicHandlerServiceMock) PreviewPlaylistRules(rules PlaylistRules) (PlaylistRulePreviewDto, error) {
	return PlaylistRulePreviewDto{TrackCount: 7}, nil
}
func (m *musicHandlerServiceMock) GetPlaylistTracks(clientID string, playlistID int, page int, pageSize int) (utils.PaginationResponse[PlaylistTrackDto], error) {
	return utils.PaginationResponse[PlaylistTrackDto]{Items: []PlaylistTrackDto{{ID: 1}}}, nil
}
func (m *musicHandlerServiceMock) AddPlaylistTrack(playlistID int, fileID int) (PlaylistTrackDto, error) {
	return PlaylistTrackDto{ID: 1}, nil
}
func (m *musicHandlerServiceMock) RemovePlaylistTrack(playlistID int, fileID int) error { return nil }
func (m *musicHandlerServiceMock) ReorderPlaylistTracks(playlistID int, tracks []ReorderTrackItem) error {
	return nil
}
func (m *musicHandlerServiceMock) GetOrCreateNowPlaying() (PlaylistDto, error) {
	return PlaylistDto{ID: 1}, nil
}
func (m *musicHandlerServiceMock) GetHomeCatalog(clientID string, limit int, sort CatalogSort) (MusicHomeCatalogDto, error) {
	return MusicHomeCatalogDto{}, nil
}
func (m *musicHandlerServiceMock) GetLibraryTracks(page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{ID: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetLibraryTrackByID(fileID int) (files.FileDto, error) {
	return files.FileDto{ID: fileID}, nil
}
func (m *musicHandlerServiceMock) UpdateTrackMetadata(fileID int, patch TrackMetadataPatch) (files.FileDto, error) {
	return files.FileDto{ID: fileID}, nil
}
func (m *musicHandlerServiceMock) UpdateTracksMetadata(request BatchTracksMetadataRequest, isDryRun bool) (BatchMetadataResultDto, error) {
	return BatchMetadataResultDto{Failed: []BatchMetadataFailureDto{}}, nil
}
func (m *musicHandlerServiceMock) RenameGenre(genreKey string, name string) (GenreRenameResultDto, error) {
	return GenreRenameResultDto{Key: genreKey, Name: name}, nil
}
func (m *musicHandlerServiceMock) SearchLibraryTracks(searchText string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{ID: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetLibraryArtists(page int, pageSize int, sort CatalogSort) (utils.PaginationResponse[MusicArtistGroupDto], error) {
	return utils.PaginationResponse[MusicArtistGroupDto]{Items: []MusicArtistGroupDto{{Key: "artist", Artist: "Artist"}}}, nil
}
func (m *musicHandlerServiceMock) GetLibraryTracksByArtist(artistKey string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{ID: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetLibraryAlbums(page int, pageSize int, sort CatalogSort) (utils.PaginationResponse[MusicAlbumGroupDto], error) {
	return utils.PaginationResponse[MusicAlbumGroupDto]{Items: []MusicAlbumGroupDto{{Key: "album", Album: "Album"}}}, nil
}
func (m *musicHandlerServiceMock) GetLibraryTracksByAlbum(albumKey string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{ID: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetLibraryGenres(page int, pageSize int, sort CatalogSort) (utils.PaginationResponse[MusicGenreGroupDto], error) {
	return utils.PaginationResponse[MusicGenreGroupDto]{Items: []MusicGenreGroupDto{{Key: "genre", Genre: "Genre"}}}, nil
}
func (m *musicHandlerServiceMock) GetLibraryTracksByGenre(genreKey string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{ID: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetLibraryFolders(page int, pageSize int, sort CatalogSort) (utils.PaginationResponse[MusicFolderGroupDto], error) {
	return utils.PaginationResponse[MusicFolderGroupDto]{Items: []MusicFolderGroupDto{{Folder: "/", TrackCount: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetLibraryTracksByFolder(folderPath string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{ID: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetPlayerState(clientID string) (PlayerStateDto, error) {
	return PlayerStateDto{ID: 1, ClientID: clientID}, nil
}
func (m *musicHandlerServiceMock) UpdatePlayerState(clientID string, req UpdatePlayerStateRequest) (PlayerStateDto, error) {
	return PlayerStateDto{ID: 1, ClientID: clientID}, nil
}
func (m *musicHandlerServiceMock) RebuildAIClusters(ctx context.Context) error {
	return nil
}
func (m *musicHandlerServiceMock) GetMusic(page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{ID: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetMusicArtists(page int, pageSize int) (utils.PaginationResponse[MusicArtistDto], error) {
	return utils.PaginationResponse[MusicArtistDto]{Items: []MusicArtistDto{{Artist: "a", TrackCount: 1, AlbumCount: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetMusicByArtist(artist string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{Name: artist}}}, nil
}
func (m *musicHandlerServiceMock) GetMusicAlbums(page int, pageSize int) (utils.PaginationResponse[MusicAlbumDto], error) {
	return utils.PaginationResponse[MusicAlbumDto]{Items: []MusicAlbumDto{{Album: "x", Artist: "a", Year: "2025", TrackCount: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetMusicByAlbum(album string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{Name: album}}}, nil
}
func (m *musicHandlerServiceMock) GetMusicGenres(page int, pageSize int) (utils.PaginationResponse[MusicGenreDto], error) {
	return utils.PaginationResponse[MusicGenreDto]{Items: []MusicGenreDto{{Genre: "g", TrackCount: 1}}}, nil
}
func (m *musicHandlerServiceMock) GetMusicByGenre(genre string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{Items: []files.FileDto{{Name: genre}}}, nil
}
func (m *musicHandlerServiceMock) GetMusicFolders(page int, pageSize int) (utils.PaginationResponse[MusicFolderDto], error) {
	return utils.PaginationResponse[MusicFolderDto]{Items: []MusicFolderDto{{Folder: "/m", TrackCount: 1}}}, nil
}

type musicHandlerErrServiceMock struct {
	musicHandlerServiceMock
}

func (m *musicHandlerErrServiceMock) GetPlaylists(page int, pageSize int, nameSearch string) (utils.PaginationResponse[PlaylistDto], error) {
	return utils.PaginationResponse[PlaylistDto]{}, errors.New("list error")
}
func (m *musicHandlerErrServiceMock) GetAutomaticPlaylists(clientID string) ([]PlaylistDto, error) {
	return nil, errors.New("automatic playlists error")
}
func (m *musicHandlerErrServiceMock) CreatePlaylist(req CreatePlaylistRequest) (PlaylistDto, error) {
	return PlaylistDto{}, errors.New("create error")
}
func (m *musicHandlerErrServiceMock) UpdatePlaylist(id int, req UpdatePlaylistRequest) (PlaylistDto, error) {
	return PlaylistDto{}, errors.New("update error")
}
func (m *musicHandlerErrServiceMock) DeletePlaylist(id int) error { return errors.New("delete error") }
func (m *musicHandlerErrServiceMock) GetPlaylistTracks(clientID string, playlistID int, page int, pageSize int) (utils.PaginationResponse[PlaylistTrackDto], error) {
	return utils.PaginationResponse[PlaylistTrackDto]{}, errors.New("tracks error")
}
func (m *musicHandlerErrServiceMock) AddPlaylistTrack(playlistID int, fileID int) (PlaylistTrackDto, error) {
	return PlaylistTrackDto{}, errors.New("add error")
}
func (m *musicHandlerErrServiceMock) RemovePlaylistTrack(playlistID int, fileID int) error {
	return errors.New("remove error")
}
func (m *musicHandlerErrServiceMock) ReorderPlaylistTracks(playlistID int, tracks []ReorderTrackItem) error {
	return errors.New("reorder error")
}
func (m *musicHandlerErrServiceMock) GetOrCreateNowPlaying() (PlaylistDto, error) {
	return PlaylistDto{}, errors.New("now playing error")
}
func (m *musicHandlerErrServiceMock) GetHomeCatalog(clientID string, limit int, sort CatalogSort) (MusicHomeCatalogDto, error) {
	return MusicHomeCatalogDto{}, errors.New("home catalog error")
}
func (m *musicHandlerErrServiceMock) GetLibraryTracks(page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("library tracks error")
}
func (m *musicHandlerErrServiceMock) SearchLibraryTracks(searchText string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("search library tracks error")
}
func (m *musicHandlerErrServiceMock) GetLibraryArtists(page int, pageSize int, sort CatalogSort) (utils.PaginationResponse[MusicArtistGroupDto], error) {
	return utils.PaginationResponse[MusicArtistGroupDto]{}, errors.New("library artists error")
}
func (m *musicHandlerErrServiceMock) GetLibraryTracksByArtist(artistKey string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("artist tracks error")
}
func (m *musicHandlerErrServiceMock) GetLibraryAlbums(page int, pageSize int, sort CatalogSort) (utils.PaginationResponse[MusicAlbumGroupDto], error) {
	return utils.PaginationResponse[MusicAlbumGroupDto]{}, errors.New("library albums error")
}
func (m *musicHandlerErrServiceMock) GetLibraryTracksByAlbum(albumKey string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("album tracks error")
}
func (m *musicHandlerErrServiceMock) GetLibraryGenres(page int, pageSize int, sort CatalogSort) (utils.PaginationResponse[MusicGenreGroupDto], error) {
	return utils.PaginationResponse[MusicGenreGroupDto]{}, errors.New("library genres error")
}
func (m *musicHandlerErrServiceMock) GetLibraryTracksByGenre(genreKey string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("genre tracks error")
}
func (m *musicHandlerErrServiceMock) GetLibraryFolders(page int, pageSize int, sort CatalogSort) (utils.PaginationResponse[MusicFolderGroupDto], error) {
	return utils.PaginationResponse[MusicFolderGroupDto]{}, errors.New("library folders error")
}
func (m *musicHandlerErrServiceMock) GetLibraryTracksByFolder(folderPath string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("folder tracks error")
}
func (m *musicHandlerErrServiceMock) GetPlayerState(clientID string) (PlayerStateDto, error) {
	return PlayerStateDto{}, errors.New("state error")
}
func (m *musicHandlerErrServiceMock) UpdatePlayerState(clientID string, req UpdatePlayerStateRequest) (PlayerStateDto, error) {
	return PlayerStateDto{}, errors.New("update state error")
}
func (m *musicHandlerErrServiceMock) GetMusic(page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("music error")
}
func (m *musicHandlerErrServiceMock) GetMusicArtists(page int, pageSize int) (utils.PaginationResponse[MusicArtistDto], error) {
	return utils.PaginationResponse[MusicArtistDto]{}, errors.New("artists error")
}
func (m *musicHandlerErrServiceMock) GetMusicByArtist(artist string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("by artist error")
}
func (m *musicHandlerErrServiceMock) GetMusicAlbums(page int, pageSize int) (utils.PaginationResponse[MusicAlbumDto], error) {
	return utils.PaginationResponse[MusicAlbumDto]{}, errors.New("albums error")
}
func (m *musicHandlerErrServiceMock) GetMusicByAlbum(album string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("by album error")
}
func (m *musicHandlerErrServiceMock) GetMusicGenres(page int, pageSize int) (utils.PaginationResponse[MusicGenreDto], error) {
	return utils.PaginationResponse[MusicGenreDto]{}, errors.New("genres error")
}
func (m *musicHandlerErrServiceMock) GetMusicByGenre(genre string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
	return utils.PaginationResponse[files.FileDto]{}, errors.New("by genre error")
}
func (m *musicHandlerErrServiceMock) GetMusicFolders(page int, pageSize int) (utils.PaginationResponse[MusicFolderDto], error) {
	return utils.PaginationResponse[MusicFolderDto]{}, errors.New("folders error")
}

type musicLoggerMock struct{ logger.LoggerServiceInterface }

func (m *musicLoggerMock) CreateLog(log logger.LoggerModel, object interface{}) (logger.LoggerModel, error) {
	return logger.LoggerModel{}, nil
}
func (m *musicLoggerMock) CompleteWithSuccessLog(log logger.LoggerModel) error { return nil }
func (m *musicLoggerMock) CompleteWithErrorLog(log logger.LoggerModel, err error) error {
	return nil
}

func TestMusicHandlerEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(&musicHandlerServiceMock{}, nil, &musicRecentServiceMock{}, &musicLoggerMock{})
	router := gin.New()

	router.GET("/music/playlists", handler.GetPlaylistsHandler)
	router.GET("/music/playlists/:id", handler.GetPlaylistByIDHandler)
	router.POST("/music/playlists", handler.CreatePlaylistHandler)
	router.PUT("/music/playlists/:id", handler.UpdatePlaylistHandler)
	router.DELETE("/music/playlists/:id", handler.DeletePlaylistHandler)
	router.GET("/music/playlists/:id/tracks", handler.GetPlaylistTracksHandler)
	router.POST("/music/playlists/:id/tracks", handler.AddPlaylistTrackHandler)
	router.DELETE("/music/playlists/:id/tracks/:fileId", handler.RemovePlaylistTrackHandler)
	router.PUT("/music/playlists/:id/tracks/reorder", handler.ReorderPlaylistTracksHandler)
	router.GET("/music/playlists/now-playing", handler.GetNowPlayingHandler)
	router.GET("/music/player-state", handler.GetPlayerStateHandler)
	router.PUT("/music/player-state", handler.UpdatePlayerStateHandler)
	router.GET("/music/library/folders/:key/tracks", handler.GetLibraryTracksByFolderHandler)
	router.GET("/music/search", handler.SearchLibraryTracksHandler)
	router.GET("/files/music", handler.GetMusicHandler)
	router.GET("/files/music/artists", handler.GetMusicArtistsHandler)
	router.GET("/files/music/artists/:name", handler.GetMusicByArtistHandler)
	router.GET("/files/music/albums", handler.GetMusicAlbumsHandler)
	router.GET("/files/music/albums/:name", handler.GetMusicByAlbumHandler)
	router.GET("/files/music/genres", handler.GetMusicGenresHandler)
	router.GET("/files/music/genres/:name", handler.GetMusicByGenreHandler)
	router.GET("/files/music/folders", handler.GetMusicFoldersHandler)

	tests := []struct {
		method string
		path   string
		body   string
		code   int
	}{
		{http.MethodGet, "/music/playlists", "", http.StatusOK},
		{http.MethodGet, "/files/music", "", http.StatusOK},
		{http.MethodGet, "/files/music/artists", "", http.StatusOK},
		{http.MethodGet, "/files/music/artists/n1", "", http.StatusOK},
		{http.MethodGet, "/files/music/albums", "", http.StatusOK},
		{http.MethodGet, "/files/music/albums/a1", "", http.StatusOK},
		{http.MethodGet, "/files/music/genres", "", http.StatusOK},
		{http.MethodGet, "/files/music/genres/g1", "", http.StatusOK},
		{http.MethodGet, "/files/music/folders", "", http.StatusOK},
		{http.MethodGet, "/music/playlists/1", "", http.StatusOK},
		{http.MethodPost, "/music/playlists", `{"name":"n"}`, http.StatusCreated},
		{http.MethodPut, "/music/playlists/1", `{"name":"n2"}`, http.StatusOK},
		{http.MethodDelete, "/music/playlists/1", "", http.StatusOK},
		{http.MethodGet, "/music/playlists/1/tracks", "", http.StatusOK},
		{http.MethodGet, "/music/playlists/-1", "", http.StatusOK},
		{http.MethodGet, "/music/playlists/-3/tracks?page=2&page_size=10", "", http.StatusOK},
		{http.MethodPost, "/music/playlists/1/tracks", `{"file_id":2}`, http.StatusCreated},
		{http.MethodDelete, "/music/playlists/1/tracks/2", "", http.StatusOK},
		{http.MethodPut, "/music/playlists/1/tracks/reorder", `{"tracks":[{"file_id":2,"position":0}]}`, http.StatusOK},
		{http.MethodGet, "/music/playlists/now-playing", "", http.StatusOK},
		{http.MethodGet, "/music/player-state", "", http.StatusOK},
		{http.MethodPut, "/music/player-state", `{"volume":0.5}`, http.StatusOK},
		{http.MethodGet, "/music/library/folders/root/tracks?page=2&page_size=25", "", http.StatusOK},
		{http.MethodGet, "/music/search?q=queen&page=1&page_size=25", "", http.StatusOK},
		{http.MethodGet, "/music/playlists/404", "", http.StatusNotFound},
		{http.MethodPost, "/music/playlists", `{}`, http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.code {
				t.Fatalf("expected %d, got %d, body=%s", tc.code, w.Code, w.Body.String())
			}
		})
	}
}

func TestMusicHandlerErrorResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(&musicHandlerErrServiceMock{}, nil, &musicRecentServiceMock{}, &musicLoggerMock{})
	router := gin.New()

	router.GET("/music/playlists", handler.GetPlaylistsHandler)
	router.POST("/music/playlists", handler.CreatePlaylistHandler)
	router.PUT("/music/playlists/:id", handler.UpdatePlaylistHandler)
	router.DELETE("/music/playlists/:id", handler.DeletePlaylistHandler)
	router.GET("/music/playlists/:id/tracks", handler.GetPlaylistTracksHandler)
	router.POST("/music/playlists/:id/tracks", handler.AddPlaylistTrackHandler)
	router.DELETE("/music/playlists/:id/tracks/:fileId", handler.RemovePlaylistTrackHandler)
	router.PUT("/music/playlists/:id/tracks/reorder", handler.ReorderPlaylistTracksHandler)
	router.GET("/music/playlists/now-playing", handler.GetNowPlayingHandler)
	router.GET("/music/player-state", handler.GetPlayerStateHandler)
	router.PUT("/music/player-state", handler.UpdatePlayerStateHandler)
	router.GET("/music/library/folders/:key/tracks", handler.GetLibraryTracksByFolderHandler)
	router.GET("/music/search", handler.SearchLibraryTracksHandler)
	router.GET("/files/music", handler.GetMusicHandler)
	router.GET("/files/music/artists", handler.GetMusicArtistsHandler)
	router.GET("/files/music/artists/:name", handler.GetMusicByArtistHandler)
	router.GET("/files/music/albums", handler.GetMusicAlbumsHandler)
	router.GET("/files/music/albums/:name", handler.GetMusicByAlbumHandler)
	router.GET("/files/music/genres", handler.GetMusicGenresHandler)
	router.GET("/files/music/genres/:name", handler.GetMusicByGenreHandler)
	router.GET("/files/music/folders", handler.GetMusicFoldersHandler)

	tests := []struct {
		method string
		path   string
		body   string
		code   int
	}{
		{http.MethodGet, "/music/playlists", "", http.StatusInternalServerError},
		{http.MethodGet, "/files/music", "", http.StatusInternalServerError},
		{http.MethodGet, "/files/music/artists", "", http.StatusInternalServerError},
		{http.MethodGet, "/files/music/artists/x", "", http.StatusInternalServerError},
		{http.MethodGet, "/files/music/albums", "", http.StatusInternalServerError},
		{http.MethodGet, "/files/music/albums/x", "", http.StatusInternalServerError},
		{http.MethodGet, "/files/music/genres", "", http.StatusInternalServerError},
		{http.MethodGet, "/files/music/genres/x", "", http.StatusInternalServerError},
		{http.MethodGet, "/files/music/folders", "", http.StatusInternalServerError},
		{http.MethodPost, "/music/playlists", `{"name":"x"}`, http.StatusInternalServerError},
		{http.MethodPut, "/music/playlists/1", `{"name":"x"}`, http.StatusInternalServerError},
		{http.MethodDelete, "/music/playlists/1", "", http.StatusInternalServerError},
		{http.MethodGet, "/music/playlists/1/tracks", "", http.StatusInternalServerError},
		{http.MethodPost, "/music/playlists/1/tracks", `{"file_id":2}`, http.StatusInternalServerError},
		{http.MethodDelete, "/music/playlists/1/tracks/2", "", http.StatusInternalServerError},
		{http.MethodPut, "/music/playlists/1/tracks/reorder", `{"tracks":[{"file_id":2,"position":0}]}`, http.StatusInternalServerError},
		{http.MethodGet, "/music/playlists/now-playing", "", http.StatusInternalServerError},
		{http.MethodGet, "/music/player-state", "", http.StatusInternalServerError},
		{http.MethodPut, "/music/player-state", `{"volume":0.5}`, http.StatusInternalServerError},
		{http.MethodGet, "/music/library/folders/root/tracks", "", http.StatusInternalServerError},
		{http.MethodGet, "/music/search?q=queen", "", http.StatusInternalServerError},
		{http.MethodPut, "/music/player-state", `{`, http.StatusBadRequest},
		{http.MethodPost, "/music/playlists", `{}`, http.StatusBadRequest},
		{http.MethodPut, "/music/playlists/1/tracks/reorder", `{}`, http.StatusBadRequest},
		{http.MethodPost, "/music/playlists/1/tracks", `{}`, http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.code {
				t.Fatalf("expected %d, got %d, body=%s", tc.code, w.Code, w.Body.String())
			}
		})
	}
}

type musicStreamFilesServiceMock struct {
	files.ServiceInterface
	filePath string
	format   string
}

func (m *musicStreamFilesServiceMock) GetFileById(id int) (files.FileDto, error) {
	if m.filePath == "" {
		return files.FileDto{}, errors.New("not found")
	}
	return files.FileDto{
		ID:     id,
		Name:   "stream",
		Path:   m.filePath,
		Format: m.format,
		Type:   files.File,
	}, nil
}

func (m *musicStreamFilesServiceMock) CheckFileExistsByPath(path string) bool {
	return path == m.filePath
}

func TestMusicHandlerStreamAudio(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tmpDir := t.TempDir()
	audioPath := filepath.Join(tmpDir, "a.mp3")
	if err := os.WriteFile(audioPath, []byte("abcdefghijklmnopqrstuvwxyz"), 0644); err != nil {
		t.Fatalf("failed to create audio file: %v", err)
	}

	filesService := &musicStreamFilesServiceMock{filePath: audioPath, format: ".mp3"}
	handler := NewHandler(&musicHandlerServiceMock{}, filesService, &musicRecentServiceMock{}, &musicLoggerMock{})

	router := gin.New()
	router.GET("/files/stream/:id", handler.StreamAudioHandler)

	req := httptest.NewRequest(http.MethodGet, "/files/stream/1", nil)
	req.Header.Set("Range", "bytes=0-5")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusPartialContent {
		t.Fatalf("expected partial content, got %d", w.Code)
	}
	if got := w.Header().Get("Content-Range"); got != "bytes 0-5/26" {
		t.Fatalf("unexpected content-range for closed range: %s", got)
	}

	req = httptest.NewRequest(http.MethodGet, "/files/stream/1", nil)
	req.Header.Set("Range", "bytes=0-")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusPartialContent {
		t.Fatalf("expected partial content for open-ended range, got %d", w.Code)
	}
	if got := w.Header().Get("Content-Range"); got != "bytes 0-25/26" {
		t.Fatalf("unexpected content-range for open-ended range: %s", got)
	}

	req = httptest.NewRequest(http.MethodGet, "/files/stream/1", nil)
	req.Header.Set("Range", "bytes=-5")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusPartialContent {
		t.Fatalf("expected partial content for suffix range, got %d", w.Code)
	}
	if got := w.Header().Get("Content-Range"); got != "bytes 21-25/26" {
		t.Fatalf("unexpected content-range for suffix range: %s", got)
	}

	req = httptest.NewRequest(http.MethodGet, "/files/stream/1", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected full stream 200 without range, got %d", w.Code)
	}

	missingService := &musicStreamFilesServiceMock{filePath: filepath.Join(tmpDir, "missing.mp3"), format: ".mp3"}
	missingHandler := NewHandler(&musicHandlerServiceMock{}, missingService, &musicRecentServiceMock{}, &musicLoggerMock{})
	missingRouter := gin.New()
	missingRouter.GET("/files/stream/:id", missingHandler.StreamAudioHandler)

	req = httptest.NewRequest(http.MethodGet, "/files/stream/1", nil)
	w = httptest.NewRecorder()
	missingRouter.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for unopenable file, got %d", w.Code)
	}

	notFoundService := &musicStreamFilesServiceMock{}
	notFoundHandler := NewHandler(&musicHandlerServiceMock{}, notFoundService, &musicRecentServiceMock{}, &musicLoggerMock{})
	notFoundRouter := gin.New()
	notFoundRouter.GET("/files/stream/:id", notFoundHandler.StreamAudioHandler)

	req = httptest.NewRequest(http.MethodGet, "/files/stream/1", nil)
	w = httptest.NewRecorder()
	notFoundRouter.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing file record, got %d", w.Code)
	}
}
