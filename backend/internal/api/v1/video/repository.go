package video

import (
	"database/sql"
	"fmt"
	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/video"
	"nas-go/api/pkg/utils"
	"strings"

	"github.com/lib/pq"
)

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(database *database.DbContext) *Repository {
	return &Repository{database}
}

func (r *Repository) GetDbContext() *database.DbContext {
	return r.DbContext
}

func (r *Repository) GetVideoFileByID(id int) (VideoFileModel, error) {
	var result VideoFileModel

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetVideoFileByIDQuery, id, pq.Array(utils.VideoFormats)).Scan(
			&result.ID,
			&result.Name,
			&result.Path,
			&result.ParentPath,
			&result.Format,
			&result.Size,
			&result.CreatedAt,
			&result.UpdatedAt,
			&result.Starred,
		)
	})
	if err != nil {
		return result, fmt.Errorf("falha ao buscar video por id: %w", err)
	}

	return result, nil
}

func (r *Repository) GetVideosByParentPath(parentPath string) ([]VideoFileModel, error) {
	results := []VideoFileModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetVideosByParentPathQuery, parentPath, pq.Array(utils.VideoFormats))
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoFileModel
			if err := rows.Scan(
				&item.ID,
				&item.Name,
				&item.Path,
				&item.ParentPath,
				&item.Format,
				&item.Size,
				&item.CreatedAt,
				&item.UpdatedAt,
				&item.Starred,
			); err != nil {
				return err
			}
			results = append(results, item)
		}
		return nil
	})
	if err != nil {
		return results, fmt.Errorf("falha ao buscar videos por pasta: %w", err)
	}

	return results, nil
}

func (r *Repository) GetPlaylistByContext(contextType string, sourcePath string) (VideoPlaylistModel, error) {
	var playlist VideoPlaylistModel

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetPlaylistByContextQuery, contextType, sourcePath).Scan(
			&playlist.ID,
			&playlist.Type,
			&playlist.SourcePath,
			&playlist.Name,
			&playlist.NameKey,
			&playlist.IsHidden,
			&playlist.IsAuto,
			&playlist.GroupMode,
			&playlist.Classification,
			&playlist.CreatedAt,
			&playlist.UpdatedAt,
			&playlist.LastPlayedAt,
		)
	})
	if err != nil {
		return playlist, fmt.Errorf("falha ao buscar playlist de contexto: %w", err)
	}

	return playlist, nil
}

func (r *Repository) CreatePlaylist(tx *sql.Tx, contextType string, sourcePath string) (VideoPlaylistModel, error) {
	playlist := VideoPlaylistModel{Type: contextType, SourcePath: sourcePath, Name: sourcePath}
	err := tx.QueryRow(queries.CreatePlaylistQuery, contextType, sourcePath, sourcePath).Scan(
		&playlist.ID,
		&playlist.Type,
		&playlist.SourcePath,
		&playlist.Name,
		&playlist.NameKey,
		&playlist.IsHidden,
		&playlist.IsAuto,
		&playlist.GroupMode,
		&playlist.Classification,
		&playlist.CreatedAt,
		&playlist.UpdatedAt,
		&playlist.LastPlayedAt,
	)
	if err != nil {
		return playlist, fmt.Errorf("falha ao criar playlist de video: %w", err)
	}
	return playlist, nil
}

func (r *Repository) ReplacePlaylistItems(tx *sql.Tx, playlistID int, videoIDs []int) error {
	_, err := tx.Exec(queries.DeletePlaylistItemsQuery, playlistID)
	if err != nil {
		return fmt.Errorf("falha ao limpar itens da playlist: %w", err)
	}

	if len(videoIDs) == 0 {
		return nil
	}

	_, err = tx.Exec(queries.InsertPlaylistItemsQuery, playlistID, pq.Array(videoIDs))
	if err != nil {
		return fmt.Errorf("falha ao substituir itens da playlist: %w", err)
	}
	return nil
}

func (r *Repository) GetPlaylistItems(playlistID int) ([]VideoPlaylistItemModel, error) {
	items := []VideoPlaylistItemModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetPlaylistItemsQuery, playlistID)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoPlaylistItemModel
			if err := rows.Scan(
				&item.ID,
				&item.PlaylistID,
				&item.VideoID,
				&item.OrderIndex,
				&item.SourceKind,
				&item.Video.Name,
				&item.Video.Path,
				&item.Video.ParentPath,
				&item.Video.Format,
				&item.Video.Size,
				&item.Video.CreatedAt,
				&item.Video.UpdatedAt,
				&item.Video.Starred,
			); err != nil {
				return err
			}
			item.Video.ID = item.VideoID
			items = append(items, item)
		}
		return nil
	})
	if err != nil {
		return items, fmt.Errorf("falha ao buscar itens da playlist: %w", err)
	}

	return items, nil
}

func (r *Repository) GetPlaybackState(clientID string) (VideoPlaybackStateModel, error) {
	var state VideoPlaybackStateModel

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetPlaybackStateQuery, clientID).Scan(
			&state.ID,
			&state.ClientID,
			&state.PlaylistID,
			&state.VideoID,
			&state.CurrentTime,
			&state.Duration,
			&state.IsPaused,
			&state.Completed,
			&state.LastUpdate,
		)
	})
	if err != nil {
		return state, fmt.Errorf("falha ao buscar estado de reproducao: %w", err)
	}

	return state, nil
}

func (r *Repository) UpsertPlaybackState(tx *sql.Tx, state VideoPlaybackStateModel) (VideoPlaybackStateModel, error) {
	err := tx.QueryRow(
		queries.UpsertPlaybackStateQuery,
		state.ClientID,
		state.PlaylistID,
		state.VideoID,
		state.CurrentTime,
		state.Duration,
		state.IsPaused,
		state.Completed,
	).Scan(&state.ID, &state.LastUpdate)
	if err != nil {
		return state, fmt.Errorf("falha ao salvar estado de reproducao: %w", err)
	}
	return state, nil
}

func (r *Repository) GetVideoWatchProgress(clientID string, videoID int) (VideoWatchProgressModel, error) {
	var progress VideoWatchProgressModel

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetVideoWatchProgressQuery, clientID, videoID).Scan(
			&progress.ClientID,
			&progress.VideoID,
			&progress.PositionSeconds,
			&progress.DurationSeconds,
			&progress.Completed,
			&progress.UpdatedAt,
		)
	})
	if err != nil {
		return progress, fmt.Errorf("falha ao buscar progresso do video: %w", err)
	}

	return progress, nil
}

func (r *Repository) GetVideoWatchProgressByVideos(clientID string, videoIDs []int) ([]VideoWatchProgressModel, error) {
	progressList := []VideoWatchProgressModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetVideoWatchProgressByVideosQuery, clientID, pq.Array(videoIDs))
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var progress VideoWatchProgressModel
			if err := rows.Scan(
				&progress.ClientID,
				&progress.VideoID,
				&progress.PositionSeconds,
				&progress.DurationSeconds,
				&progress.Completed,
				&progress.UpdatedAt,
			); err != nil {
				return err
			}
			progressList = append(progressList, progress)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao buscar progresso dos videos: %w", err)
	}

	return progressList, nil
}

func (r *Repository) UpsertVideoWatchProgress(tx *sql.Tx, progress VideoWatchProgressModel) (VideoWatchProgressModel, error) {
	err := tx.QueryRow(
		queries.UpsertVideoWatchProgressQuery,
		progress.ClientID,
		progress.VideoID,
		progress.PositionSeconds,
		progress.DurationSeconds,
		progress.Completed,
	).Scan(&progress.UpdatedAt)
	if err != nil {
		return progress, fmt.Errorf("falha ao salvar progresso do video: %w", err)
	}
	return progress, nil
}

func (r *Repository) GetContinueWatchingVideos(clientID string, limit int) ([]ContinueWatchingModel, error) {
	results := []ContinueWatchingModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetContinueWatchingVideosQuery, clientID, limit)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item ContinueWatchingModel
			if err := rows.Scan(
				&item.ID,
				&item.Name,
				&item.Path,
				&item.ParentPath,
				&item.Format,
				&item.Size,
				&item.CreatedAt,
				&item.UpdatedAt,
				&item.Starred,
				&item.VideoFileModel.DurationSeconds,
				&item.Width,
				&item.Height,
				&item.VideoCodec,
				&item.PositionSeconds,
				&item.DurationSeconds,
				&item.ProgressUpdatedAt,
				&item.SeriesPlaylistID,
				&item.SeriesName,
				&item.SeriesSeason,
				&item.SeriesEpisode,
			); err != nil {
				return err
			}
			results = append(results, item)
		}

		return rows.Err()
	})
	if err != nil {
		return results, fmt.Errorf("falha ao buscar videos em andamento: %w", err)
	}

	return results, nil
}

func (r *Repository) TouchPlaylist(tx *sql.Tx, playlistID int) error {
	_, err := tx.Exec(queries.TouchPlaylistQuery, playlistID)
	if err != nil {
		return fmt.Errorf("falha ao atualizar last_played da playlist: %w", err)
	}
	return nil
}

func (r *Repository) GetCatalogVideos(limit int) ([]VideoFileModel, error) {
	results := []VideoFileModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetCatalogVideosQuery, pq.Array(utils.VideoFormats), limit)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoFileModel
			if err := rows.Scan(
				&item.ID,
				&item.Name,
				&item.Path,
				&item.ParentPath,
				&item.Format,
				&item.Size,
				&item.CreatedAt,
				&item.UpdatedAt,
				&item.Starred,
				&item.PersistedClassification,
			); err != nil {
				return err
			}
			results = append(results, item)
		}

		return nil
	})
	if err != nil {
		return results, fmt.Errorf("falha ao buscar videos para catalogo: %w", err)
	}

	return results, nil
}

func (r *Repository) GetRecentVideos(limit int) ([]VideoFileModel, error) {
	results := []VideoFileModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetRecentVideosQuery, pq.Array(utils.VideoFormats), limit)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoFileModel
			if err := rows.Scan(
				&item.ID,
				&item.Name,
				&item.Path,
				&item.ParentPath,
				&item.Format,
				&item.Size,
				&item.CreatedAt,
				&item.UpdatedAt,
				&item.Starred,
			); err != nil {
				return err
			}
			results = append(results, item)
		}

		return nil
	})
	if err != nil {
		return results, fmt.Errorf("falha ao buscar videos recentes: %w", err)
	}

	return results, nil
}

func (r *Repository) UpsertAutoPlaylist(tx *sql.Tx, contextType, sourcePath, name string, nameKey sql.NullString, groupMode, classification string) (VideoPlaylistModel, error) {
	playlist := VideoPlaylistModel{}
	err := tx.QueryRow(
		queries.UpsertAutoPlaylistQuery,
		contextType,
		sourcePath,
		name,
		nameKey,
		groupMode,
		classification,
	).Scan(
		&playlist.ID,
		&playlist.Type,
		&playlist.SourcePath,
		&playlist.Name,
		&playlist.NameKey,
		&playlist.IsHidden,
		&playlist.IsAuto,
		&playlist.GroupMode,
		&playlist.Classification,
		&playlist.CreatedAt,
		&playlist.UpdatedAt,
		&playlist.LastPlayedAt,
	)
	if err != nil {
		return playlist, fmt.Errorf("falha ao criar/atualizar playlist inteligente: %w", err)
	}

	return playlist, nil
}

func (r *Repository) DeleteAutoPlaylistItems(tx *sql.Tx, playlistID int) error {
	_, err := tx.Exec(queries.DeleteAutoPlaylistItemsQuery, playlistID)
	if err != nil {
		return fmt.Errorf("falha ao limpar itens auto da playlist: %w", err)
	}
	return nil
}

func (r *Repository) DeleteStaleAutoPlaylists(tx *sql.Tx, keptPlaylistIDs []int) error {
	_, err := tx.Exec(queries.DeleteStaleAutoPlaylistsQuery, pq.Array(keptPlaylistIDs))
	if err != nil {
		return fmt.Errorf("falha ao remover playlists automaticas obsoletas: %w", err)
	}
	return nil
}

func (r *Repository) InsertPlaylistItemsWithSource(tx *sql.Tx, playlistID int, videoIDs []int, sourceKind string) error {
	if len(videoIDs) == 0 {
		return nil
	}
	_, err := tx.Exec(queries.InsertPlaylistItemsWithSourceQuery, playlistID, pq.Array(videoIDs), sourceKind)
	if err != nil {
		return fmt.Errorf("falha ao inserir itens na playlist com source_kind=%s: %w", sourceKind, err)
	}
	return nil
}

func (r *Repository) InsertSeriesPlaylistItems(tx *sql.Tx, playlistID int, items []SeriesPlaylistItemInput, sourceKind string) error {
	if len(items) == 0 {
		return nil
	}
	videoIDs := make([]int64, len(items))
	seasons := make([]sql.NullInt64, len(items))
	episodes := make([]sql.NullInt64, len(items))
	for position, item := range items {
		videoIDs[position] = int64(item.VideoID)
		seasons[position] = item.Season
		episodes[position] = item.Episode
	}
	_, err := tx.Exec(
		queries.InsertSeriesPlaylistItemsQuery,
		playlistID,
		pq.Array(videoIDs),
		sourceKind,
		pq.Array(seasons),
		pq.Array(episodes),
	)
	if err != nil {
		return fmt.Errorf("falha ao inserir itens de serie na playlist com source_kind=%s: %w", sourceKind, err)
	}
	return nil
}

func (r *Repository) GetVideoEpisodeOverrides(videoIDs []int) (map[int]VideoEpisodeOverrideModel, error) {
	overridesByVideoID := map[int]VideoEpisodeOverrideModel{}
	if len(videoIDs) == 0 {
		return overridesByVideoID, nil
	}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetVideoEpisodeOverridesQuery, pq.Array(videoIDs))
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var override VideoEpisodeOverrideModel
			if err := rows.Scan(&override.VideoID, &override.Season, &override.Episode); err != nil {
				return err
			}
			overridesByVideoID[override.VideoID] = override
		}
		return rows.Err()
	})
	if err != nil {
		return overridesByVideoID, fmt.Errorf("falha ao buscar correcoes manuais de episodio: %w", err)
	}
	return overridesByVideoID, nil
}

func (r *Repository) GetAutoPlaylistItemsForRenumbering(tx *sql.Tx, playlistID int) ([]AutoPlaylistItemForRenumberingModel, error) {
	rows, err := tx.Query(queries.GetAutoPlaylistItemsForRenumberingQuery, playlistID)
	if err != nil {
		return nil, fmt.Errorf("falha ao buscar itens automaticos da playlist: %w", err)
	}
	defer rows.Close()

	items := []AutoPlaylistItemForRenumberingModel{}
	for rows.Next() {
		var item AutoPlaylistItemForRenumberingModel
		if err := rows.Scan(
			&item.ItemID,
			&item.VideoID,
			&item.OrderIndex,
			&item.Name,
			&item.AutomaticSeason,
			&item.AutomaticEpisode,
			&item.OverrideSeason,
			&item.OverrideEpisode,
		); err != nil {
			return nil, fmt.Errorf("falha ao ler itens automaticos da playlist: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("falha ao ler itens automaticos da playlist: %w", err)
	}
	return items, nil
}

func (r *Repository) UpdatePlaylistItemOrder(tx *sql.Tx, playlistID int, itemIDs []int, orderIndexes []int) error {
	if len(itemIDs) == 0 {
		return nil
	}
	_, err := tx.Exec(queries.UpdatePlaylistItemOrderQuery, playlistID, pq.Array(itemIDs), pq.Array(orderIndexes))
	if err != nil {
		return fmt.Errorf("falha ao atualizar ordem dos itens da playlist: %w", err)
	}
	return nil
}

func (r *Repository) RenumberPlaylistItems(tx *sql.Tx, playlistID int) error {
	_, err := tx.Exec(queries.RenumberPlaylistItemsQuery, playlistID)
	if err != nil {
		return fmt.Errorf("falha ao renumerar itens da playlist: %w", err)
	}
	return nil
}

func (r *Repository) GetPlaylistExclusions(playlistID int) (map[int]bool, error) {
	exclusions := map[int]bool{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetPlaylistExclusionsQuery, playlistID)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var videoID int
			if err := rows.Scan(&videoID); err != nil {
				return err
			}
			exclusions[videoID] = true
		}
		return nil
	})
	if err != nil {
		return exclusions, fmt.Errorf("falha ao buscar exclusoes da playlist: %w", err)
	}

	return exclusions, nil
}

func scanPlaylistSummaryRows(rows *sql.Rows) ([]VideoPlaylistModel, error) {
	playlists := []VideoPlaylistModel{}
	for rows.Next() {
		var item VideoPlaylistModel
		if err := rows.Scan(
			&item.ID,
			&item.Type,
			&item.SourcePath,
			&item.Name,
			&item.NameKey,
			&item.IsHidden,
			&item.IsAuto,
			&item.GroupMode,
			&item.Classification,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.LastPlayedAt,
			&item.ItemCount,
			&item.CoverVideoID,
		); err != nil {
			return nil, err
		}
		playlists = append(playlists, item)
	}
	return playlists, rows.Err()
}

func (r *Repository) GetVideoPlaylists(includeHidden bool) ([]VideoPlaylistModel, error) {
	playlists := []VideoPlaylistModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetVideoPlaylistsQuery, includeHidden)
		if err != nil {
			return err
		}
		defer rows.Close()

		scannedPlaylists, err := scanPlaylistSummaryRows(rows)
		if err != nil {
			return err
		}
		playlists = scannedPlaylists
		return nil
	})
	if err != nil {
		return playlists, fmt.Errorf("falha ao listar playlists de video: %w", err)
	}

	return playlists, nil
}

func (r *Repository) GetVideoPlaylistsBySection(filter PlaylistSectionFilter, limit int, offset int) ([]VideoPlaylistModel, error) {
	playlists := []VideoPlaylistModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(
			queries.GetVideoPlaylistsBySectionQuery,
			pq.Array(filter.Classifications),
			filter.PlaylistType,
			limit,
			offset,
		)
		if err != nil {
			return err
		}
		defer rows.Close()

		scannedPlaylists, err := scanPlaylistSummaryRows(rows)
		if err != nil {
			return err
		}
		playlists = scannedPlaylists
		return nil
	})
	if err != nil {
		return playlists, fmt.Errorf("falha ao listar playlists de video por secao: %w", err)
	}

	return playlists, nil
}

func (r *Repository) SearchVideoPlaylists(searchPattern string, matchingNameKeys []string, limit int, offset int) ([]VideoPlaylistModel, error) {
	playlists := []VideoPlaylistModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.SearchVideoPlaylistsQuery, searchPattern, limit, offset, pq.Array(matchingNameKeys))
		if err != nil {
			return err
		}
		defer rows.Close()

		scannedPlaylists, err := scanPlaylistSummaryRows(rows)
		if err != nil {
			return err
		}
		playlists = scannedPlaylists
		return nil
	})
	if err != nil {
		return playlists, fmt.Errorf("falha ao buscar playlists de video: %w", err)
	}

	return playlists, nil
}

func (r *Repository) GetHiddenVideoPlaylists(limit int, offset int) ([]VideoPlaylistModel, error) {
	playlists := []VideoPlaylistModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetVideoPlaylistsHiddenQuery, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()

		scannedPlaylists, err := scanPlaylistSummaryRows(rows)
		if err != nil {
			return err
		}
		playlists = scannedPlaylists
		return nil
	})
	if err != nil {
		return playlists, fmt.Errorf("falha ao listar playlists de video ocultas: %w", err)
	}

	return playlists, nil
}

func (r *Repository) GetVideoPlaylistMemberships(includeHidden bool) ([]VideoPlaylistMembershipModel, error) {
	memberships := []VideoPlaylistMembershipModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetVideoPlaylistMembershipsQuery, includeHidden)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var membership VideoPlaylistMembershipModel
			if err := rows.Scan(&membership.PlaylistID, &membership.VideoID); err != nil {
				return err
			}
			memberships = append(memberships, membership)
		}

		return nil
	})
	if err != nil {
		return memberships, fmt.Errorf("falha ao buscar membros das playlists de video: %w", err)
	}

	return memberships, nil
}

func (r *Repository) GetVideoPlaylistsByVideo(videoID int) ([]VideoPlaylistOfVideoModel, error) {
	playlists := []VideoPlaylistOfVideoModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetVideoPlaylistsByVideoQuery, videoID)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var playlist VideoPlaylistOfVideoModel
			if err := rows.Scan(&playlist.ID, &playlist.Name, &playlist.NameKey, &playlist.Type); err != nil {
				return err
			}
			playlists = append(playlists, playlist)
		}

		return rows.Err()
	})
	if err != nil {
		return playlists, fmt.Errorf("falha ao buscar playlists do video: %w", err)
	}

	return playlists, nil
}

func (r *Repository) GetVideoPlaylistByID(id int) (VideoPlaylistModel, error) {
	var playlist VideoPlaylistModel

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetVideoPlaylistByIDQuery, id).Scan(
			&playlist.ID,
			&playlist.Type,
			&playlist.SourcePath,
			&playlist.Name,
			&playlist.NameKey,
			&playlist.IsHidden,
			&playlist.IsAuto,
			&playlist.GroupMode,
			&playlist.Classification,
			&playlist.CreatedAt,
			&playlist.UpdatedAt,
			&playlist.LastPlayedAt,
			&playlist.CoverVideoID,
		)
	})
	if err != nil {
		return playlist, fmt.Errorf("falha ao obter playlist de video por id: %w", err)
	}

	return playlist, nil
}

func (r *Repository) CountVideoPlaylistItems(playlistID int) (int, error) {
	var itemCount int
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.CountVideoPlaylistItemsQuery, playlistID).Scan(&itemCount)
	})
	if err != nil {
		return 0, fmt.Errorf("falha ao contar itens da playlist de video: %w", err)
	}

	return itemCount, nil
}

func (r *Repository) GetVideoPlaylistItemsDetailed(playlistID int) ([]VideoPlaylistItemModel, error) {
	return r.queryPlaylistItems(queries.GetVideoPlaylistItemsDetailedQuery, playlistID)
}

func (r *Repository) GetVideoPlaylistItemsPage(playlistID int, season *int, limit int, offset int) ([]VideoPlaylistItemModel, error) {
	return r.queryPlaylistItems(queries.GetVideoPlaylistItemsPageQuery, playlistID, limit, offset, nullableSeasonArgument(season))
}

func (r *Repository) queryPlaylistItems(query string, arguments ...any) ([]VideoPlaylistItemModel, error) {
	items := []VideoPlaylistItemModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(query, arguments...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoPlaylistItemModel
			if err := rows.Scan(
				&item.ID,
				&item.PlaylistID,
				&item.VideoID,
				&item.OrderIndex,
				&item.SourceKind,
				&item.Video.Name,
				&item.Video.Path,
				&item.Video.ParentPath,
				&item.Video.Format,
				&item.Video.Size,
				&item.Video.CreatedAt,
				&item.Video.UpdatedAt,
				&item.Video.Starred,
				&item.Video.DurationSeconds,
				&item.Video.Width,
				&item.Video.Height,
				&item.Video.VideoCodec,
				&item.Season,
				&item.Episode,
			); err != nil {
				return err
			}
			item.Video.ID = item.VideoID
			items = append(items, item)
		}
		return nil
	})
	if err != nil {
		return items, fmt.Errorf("falha ao buscar itens detalhados da playlist de video: %w", err)
	}

	return items, nil
}

func (r *Repository) SetPlaylistHidden(tx *sql.Tx, playlistID int, hidden bool) error {
	result, err := tx.Exec(queries.SetPlaylistHiddenQuery, playlistID, hidden)
	if err != nil {
		return fmt.Errorf("falha ao atualizar ocultacao da playlist: %w", err)
	}
	affectedRows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("falha ao confirmar ocultacao da playlist: %w", err)
	}
	if affectedRows == 0 {
		return fmt.Errorf("playlist %d: %w", playlistID, sql.ErrNoRows)
	}
	return nil
}

func (r *Repository) AddPlaylistVideoManual(tx *sql.Tx, playlistID int, videoID int) error {
	_, err := tx.Exec(queries.AddPlaylistVideoManualQuery, playlistID, videoID)
	if err != nil {
		return fmt.Errorf("falha ao adicionar video manualmente na playlist: %w", err)
	}
	return nil
}

func (r *Repository) RemovePlaylistVideo(tx *sql.Tx, playlistID int, videoID int) error {
	_, err := tx.Exec(queries.RemovePlaylistVideoQuery, playlistID, videoID)
	if err != nil {
		return fmt.Errorf("falha ao remover video da playlist: %w", err)
	}
	return nil
}

func (r *Repository) UpsertPlaylistExclusion(tx *sql.Tx, playlistID int, videoID int) error {
	_, err := tx.Exec(queries.UpsertPlaylistExclusionQuery, playlistID, videoID)
	if err != nil {
		return fmt.Errorf("falha ao marcar exclusao manual de video da playlist: %w", err)
	}
	return nil
}

func (r *Repository) DeletePlaylistExclusion(tx *sql.Tx, playlistID int, videoID int) error {
	_, err := tx.Exec(queries.DeletePlaylistExclusionQuery, playlistID, videoID)
	if err != nil {
		return fmt.Errorf("falha ao remover exclusao manual da playlist: %w", err)
	}
	return nil
}

func (r *Repository) GetUnassignedVideos(limit int) ([]VideoFileModel, error) {
	results := []VideoFileModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetUnassignedVideosQuery, pq.Array(utils.VideoFormats), limit)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoFileModel
			if err := rows.Scan(
				&item.ID,
				&item.Name,
				&item.Path,
				&item.ParentPath,
				&item.Format,
				&item.Size,
				&item.CreatedAt,
				&item.UpdatedAt,
				&item.Starred,
			); err != nil {
				return err
			}
			results = append(results, item)
		}
		return nil
	})
	if err != nil {
		return results, fmt.Errorf("falha ao listar videos sem playlist: %w", err)
	}

	return results, nil
}

func (r *Repository) ListLibraryVideos(request LibraryVideosRequest) (utils.PaginationResponse[VideoFileModel], error) {
	paginationResponse := utils.PaginationResponse[VideoFileModel]{
		Items: []VideoFileModel{},
		Pagination: utils.Pagination{
			Page:     request.Page,
			PageSize: request.PageSize,
			HasNext:  false,
			HasPrev:  false,
		},
	}

	searchPattern := ""
	if trimmedSearch := strings.TrimSpace(request.SearchQuery); trimmedSearch != "" {
		searchPattern = utils.BuildContainsLikePattern(trimmedSearch)
	}

	args := []any{
		pq.Array(utils.VideoFormats),
		searchPattern,
		request.PageSize + 1,
		utils.CalculateOffset(request.Page, request.PageSize),
		pq.Array(request.Filters.Formats),
		request.Filters.MinHeight,
		request.Filters.MaxHeightExclusive,
		request.Filters.MinDurationSeconds,
		request.Filters.MaxDurationSeconds,
	}

	libraryVideosQuery, err := libraryVideosQueryFor(request.Ordering)
	if err != nil {
		return paginationResponse, err
	}

	err = r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(libraryVideosQuery, args...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoFileModel
			scanTargets := append([]any{
				&item.ID,
				&item.Name,
				&item.Path,
				&item.ParentPath,
				&item.Format,
				&item.Size,
				&item.CreatedAt,
				&item.UpdatedAt,
				&item.Starred,
			}, technicalMetadataScanTargets(&item)...)
			if err := rows.Scan(scanTargets...); err != nil {
				return err
			}
			paginationResponse.Items = append(paginationResponse.Items, item)
		}

		return nil
	})
	if err != nil {
		return paginationResponse, fmt.Errorf("falha ao buscar biblioteca de videos: %w", err)
	}

	paginationResponse.UpdatePagination()
	return paginationResponse, nil
}

func (r *Repository) CheckVideoInPlaylist(playlistID int, videoID int) (bool, error) {
	var count int
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.CheckVideoInPlaylistQuery, playlistID, videoID).Scan(&count)
	})
	if err != nil {
		return false, fmt.Errorf("falha ao validar video na playlist: %w", err)
	}
	return count > 0, nil
}

func (r *Repository) UpdatePlaylistName(tx *sql.Tx, playlistID int, name string) error {
	_, err := tx.Exec(queries.UpdatePlaylistNameQuery, playlistID, name)
	if err != nil {
		return fmt.Errorf("falha ao atualizar nome da playlist: %w", err)
	}
	return nil
}

func (r *Repository) ReorderPlaylistItems(tx *sql.Tx, playlistID int, videoIDs []int, orderIndices []int) error {
	_, err := tx.Exec(queries.ReorderPlaylistItemQuery, playlistID, pq.Array(videoIDs), pq.Array(orderIndices))
	if err != nil {
		return fmt.Errorf("falha ao reordenar itens da playlist: %w", err)
	}
	return nil
}

func (r *Repository) GetAllVideosWithMetadata() ([]VideoWithMetadataModel, error) {
	results := []VideoWithMetadataModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetAllVideosWithMetadataQuery, pq.Array(utils.VideoFormats))
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoWithMetadataModel
			if err := rows.Scan(
				&item.ID,
				&item.Name,
				&item.Path,
				&item.ParentPath,
				&item.Format,
				&item.Size,
				&item.CreatedAt,
				&item.UpdatedAt,
				&item.MetaDuration,
				&item.MetaWidth,
				&item.MetaHeight,
				&item.MetaFrameRate,
				&item.MetaCodecName,
				&item.MetaAspectRatio,
				&item.MetaAudioChannels,
				&item.MetaAudioCodec,
				&item.MetaAudioSampleRate,
				&item.MetaClassification,
				&item.IsClassificationOverride,
				&item.CaptureTitle,
				&item.CaptureSeason,
				&item.CaptureEpisode,
			); err != nil {
				return err
			}
			results = append(results, item)
		}
		return nil
	})
	if err != nil {
		return results, fmt.Errorf("falha ao buscar videos com metadados para agrupamento: %w", err)
	}

	return results, nil
}

func (r *Repository) InsertBehaviorEvent(tx *sql.Tx, event VideoBehaviorEventModel) (VideoBehaviorEventModel, error) {
	err := tx.QueryRow(
		queries.InsertBehaviorEventQuery,
		event.ClientID,
		event.VideoID,
		event.PlaylistID,
		event.EventType,
		event.Position,
		event.Duration,
		event.WatchedPct,
	).Scan(&event.ID, &event.CreatedAt)
	if err != nil {
		return event, fmt.Errorf("falha ao registrar evento de comportamento: %w", err)
	}
	return event, nil
}

func (r *Repository) ListRecentBehaviorEventsByType(eventType string, limit int) ([]VideoBehaviorEventModel, error) {
	results := []VideoBehaviorEventModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.ListRecentBehaviorEventsByTypeQuery, eventType, limit)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoBehaviorEventModel
			if err := rows.Scan(
				&item.ID,
				&item.ClientID,
				&item.VideoID,
				&item.PlaylistID,
				&item.EventType,
				&item.Position,
				&item.Duration,
				&item.WatchedPct,
				&item.CreatedAt,
			); err != nil {
				return err
			}
			results = append(results, item)
		}
		return rows.Err()
	})
	if err != nil {
		return results, fmt.Errorf("falha ao buscar eventos de comportamento por tipo: %w", err)
	}

	return results, nil
}

func (r *Repository) ListRecentVideoWatchProgress(limit int) ([]VideoWatchProgressModel, error) {
	results := []VideoWatchProgressModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.ListRecentVideoWatchProgressQuery, limit)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var item VideoWatchProgressModel
			if err := rows.Scan(
				&item.ClientID,
				&item.VideoID,
				&item.PositionSeconds,
				&item.DurationSeconds,
				&item.Completed,
				&item.UpdatedAt,
			); err != nil {
				return err
			}
			results = append(results, item)
		}
		return rows.Err()
	})
	if err != nil {
		return results, fmt.Errorf("falha ao buscar progresso recente de videos: %w", err)
	}

	return results, nil
}

func nullableSeasonArgument(season *int) sql.NullInt64 {
	if season == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*season), Valid: true}
}
