package analytics

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/analytics"
	"nas-go/api/pkg/utils"

	"github.com/lib/pq"
)

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(database *database.DbContext) *Repository {
	return &Repository{DbContext: database}
}

func (r *Repository) GetDbContext() *database.DbContext {
	return r.DbContext
}

func (r *Repository) GetStorageKpis(period PeriodConfig) (StorageKpisModel, error) {
	var result StorageKpisModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.StorageKPIsQuery, period.Interval).Scan(
			&result.UsedBytes,
			&result.GrowthBytes,
			&result.FilesAdded,
			&result.FilesTotal,
			&result.FoldersTotal,
		)
	})
	if err != nil {
		return result, fmt.Errorf("analytics storage kpis failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetStorageTiers() (StorageTiersModel, error) {
	var tiers StorageTiersModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.StorageTiersQuery).Scan(&tiers.HotBytes, &tiers.ColdBytes)
	})
	if err != nil {
		return tiers, fmt.Errorf("analytics storage tiers failed: %w", err)
	}
	return tiers, nil
}

func (r *Repository) GetStorageTimeSeries(period PeriodConfig) ([]StorageTimeSeriesModel, error) {
	result := []StorageTimeSeriesModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.StorageTimeSeriesQuery, period.Interval)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var point StorageTimeSeriesModel
			if err := rows.Scan(&point.Date, &point.UsedBytes); err != nil {
				return err
			}
			result = append(result, point)
		}
		return rows.Err()
	})
	if err != nil {
		return result, fmt.Errorf("analytics storage timeseries failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetTypeDistribution() ([]TypeDistributionModel, error) {
	result := []TypeDistributionModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(
			queries.TypeDistributionQuery,
			pq.Array(DuplicateCategoryVideo.includedFormats()),
			pq.Array(DuplicateCategoryImage.includedFormats()),
			pq.Array(DuplicateCategoryAudio.includedFormats()),
			pq.Array(DuplicateCategoryDocument.includedFormats()),
		)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item TypeDistributionModel
			if err := rows.Scan(&item.Category, &item.Count, &item.Bytes); err != nil {
				return err
			}
			result = append(result, item)
		}
		return rows.Err()
	})
	if err != nil {
		return result, fmt.Errorf("analytics type distribution failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetExtensionDistribution(limit int) ([]ExtensionDistributionModel, error) {
	result := []ExtensionDistributionModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.ExtensionDistributionQuery, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item ExtensionDistributionModel
			if err := rows.Scan(&item.Extension, &item.Count, &item.Bytes); err != nil {
				return err
			}
			if strings.EqualFold(item.Extension, "<none>") {
				item.Extension = "unknown"
			}
			result = append(result, item)
		}
		return rows.Err()
	})
	if err != nil {
		return result, fmt.Errorf("analytics extension distribution failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetRecentFiles(limit int) ([]RecentFileModel, error) {
	result := []RecentFileModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.RecentFilesQuery, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item RecentFileModel
			if err := rows.Scan(&item.ID, &item.Name, &item.Path, &item.ParentPath, &item.Size, &item.Format, &item.CreatedAt, &item.UpdatedAt); err != nil {
				return err
			}
			result = append(result, item)
		}
		return rows.Err()
	})
	if err != nil {
		return result, fmt.Errorf("analytics recent files failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetTopFolders(limit int) ([]FolderUsageModel, error) {
	result := []FolderUsageModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.FolderSizeRankQuery, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item FolderUsageModel
			if err := rows.Scan(&item.ParentPath, &item.TotalFiles, &item.TotalBytes, &item.LastModified); err != nil {
				return err
			}
			result = append(result, item)
		}
		return rows.Err()
	})
	if err != nil {
		return result, fmt.Errorf("analytics top folders failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetHotFolders(period PeriodConfig, limit int) ([]FolderHotModel, error) {
	result := []FolderHotModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.FolderHotRankQuery, period.Interval, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item FolderHotModel
			if err := rows.Scan(&item.ParentPath, &item.NewFiles, &item.AddedBytes, &item.LastEvent); err != nil {
				return err
			}
			result = append(result, item)
		}
		return rows.Err()
	})
	if err != nil {
		return result, fmt.Errorf("analytics hot folders failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetDuplicatesSummary() (DuplicatesSummaryModel, error) {
	return r.queryDuplicatesSummary(queries.DuplicatesSummaryQuery)
}

func (r *Repository) GetImageDuplicatesSummary() (DuplicatesSummaryModel, error) {
	return r.queryDuplicatesSummary(queries.DuplicatesSummaryImagesQuery, pq.Array(utils.ImageFormats))
}

func (r *Repository) queryDuplicatesSummary(query string, args ...any) (DuplicatesSummaryModel, error) {
	var result DuplicatesSummaryModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(query, args...).Scan(
			&result.GroupsTotal,
			&result.FilesTotal,
			&result.ReclaimableBytes,
		)
	})
	if err != nil {
		return result, fmt.Errorf("analytics duplicates summary failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetDuplicateGroups(limit int) ([]DuplicateGroupModel, error) {
	return r.queryDuplicateGroups(queries.DuplicatesTopGroupsQuery, limit)
}

func (r *Repository) GetImageDuplicateGroups(limit int) ([]DuplicateGroupModel, error) {
	return r.queryDuplicateGroups(queries.DuplicatesTopGroupsImagesQuery, pq.Array(utils.ImageFormats), limit)
}

func (r *Repository) queryDuplicateGroups(query string, args ...any) ([]DuplicateGroupModel, error) {
	result := []DuplicateGroupModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item DuplicateGroupModel
			if err := rows.Scan(&item.Signature, &item.Copies, &item.ItemSize, &item.ReclaimableSize, pq.Array(&item.Paths)); err != nil {
				return err
			}
			result = append(result, item)
		}
		return rows.Err()
	})
	if err != nil {
		return result, fmt.Errorf("analytics duplicate groups failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetDuplicateGroupsPage(category DuplicateCategory, page int, pageSize int) (utils.PaginationResponse[DuplicateGroupDetailModel], error) {
	groups := []DuplicateGroupDetailModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(
			queries.DuplicatesGroupsPageQuery,
			pq.Array(category.includedFormats()),
			pq.Array(category.excludedFormats()),
			pageSize+1,
			utils.CalculateOffset(page, pageSize),
		)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			group, err := scanDuplicateGroupDetail(rows)
			if err != nil {
				return err
			}
			groups = append(groups, group)
		}
		return rows.Err()
	})
	if err != nil {
		return utils.PaginationResponse[DuplicateGroupDetailModel]{}, fmt.Errorf("analytics duplicate groups page failed: %w", err)
	}
	return buildDuplicateGroupsPage(groups, page, pageSize), nil
}

func scanDuplicateGroupDetail(rows *sql.Rows) (DuplicateGroupDetailModel, error) {
	var group DuplicateGroupDetailModel
	var copiesJSON []byte
	if err := rows.Scan(&group.Signature, &group.Copies, &group.ItemSize, &group.ReclaimableSize, &copiesJSON); err != nil {
		return group, err
	}
	if err := json.Unmarshal(copiesJSON, &group.Files); err != nil {
		return group, err
	}
	group.Paths = make([]string, 0, len(group.Files))
	for _, copyFile := range group.Files {
		group.Paths = append(group.Paths, copyFile.Path)
	}
	return group, nil
}

func buildDuplicateGroupsPage(groups []DuplicateGroupDetailModel, page int, pageSize int) utils.PaginationResponse[DuplicateGroupDetailModel] {
	hasNext := len(groups) > pageSize
	if hasNext {
		groups = groups[:pageSize]
	}
	return utils.PaginationResponse[DuplicateGroupDetailModel]{
		Items: groups,
		Pagination: utils.Pagination{
			Page:     page,
			PageSize: pageSize,
			HasNext:  hasNext,
			HasPrev:  page > 1,
		},
	}
}

func (r *Repository) GetLibrarySummary() (LibrarySummaryModel, error) {
	var result LibrarySummaryModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		err := tx.QueryRow(queries.LibraryMetadataSummaryQuery).Scan(
			&result.CategorizedMedia,
			&result.AudioWithMetadata,
			&result.VideoWithMetadata,
			&result.ImageWithMetadata,
			&result.ImageClassified,
		)
		if err != nil {
			return err
		}
		result.ByMediaType, err = scanLibraryMediaTypes(tx)
		return err
	})
	if err != nil {
		return result, fmt.Errorf("analytics library summary failed: %w", err)
	}
	return result, nil
}

func scanLibraryMediaTypes(tx *sql.Tx) ([]LibraryMediaTypeModel, error) {
	rows, err := tx.Query(
		queries.LibraryMediaTypeSummaryQuery,
		pq.Array(DuplicateCategoryVideo.includedFormats()),
		pq.Array(DuplicateCategoryImage.includedFormats()),
		pq.Array(DuplicateCategoryAudio.includedFormats()),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	mediaTypes := []LibraryMediaTypeModel{}
	for rows.Next() {
		var mediaType LibraryMediaTypeModel
		if err := rows.Scan(&mediaType.MediaType, &mediaType.Total, &mediaType.WithMetadata, &mediaType.Pending, &mediaType.Failed); err != nil {
			return nil, err
		}
		mediaTypes = append(mediaTypes, mediaType)
	}
	return mediaTypes, rows.Err()
}

func (r *Repository) GetProcessingSummary() (ProcessingSummaryModel, error) {
	var result ProcessingSummaryModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.ProcessingQueueSummaryQuery).Scan(
			&result.MetadataPending,
			&result.MetadataFailed,
			&result.ThumbnailPending,
			&result.ThumbnailFailed,
			&result.RecurringTimeouts,
		)
	})
	if err != nil {
		return result, fmt.Errorf("analytics processing summary failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetHealth() (HealthModel, error) {
	result := HealthModel{RecentErrors: []LogErrorModel{}}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		if err := tx.QueryRow(queries.IndexHealthStatusQuery).Scan(
			&result.Status, &result.LastScanStart, &result.LastScanEnd,
		); err != nil && err != sql.ErrNoRows {
			return err
		}

		if err := tx.QueryRow(queries.IndexFilesTotalQuery).Scan(&result.IndexedFiles); err != nil {
			return err
		}

		if err := tx.QueryRow(queries.IndexErrorsRecentQuery).Scan(&result.ErrorsLast24h); err != nil {
			return err
		}

		errRows, err := tx.Query(queries.IndexErrorsLatestQuery, 5)
		if err != nil {
			return err
		}
		defer errRows.Close()
		for errRows.Next() {
			var item LogErrorModel
			if err := errRows.Scan(&item.Name, &item.Description, &item.CreatedAt); err != nil {
				return err
			}
			result.RecentErrors = append(result.RecentErrors, item)
		}
		return errRows.Err()
	})
	if err != nil {
		return result, fmt.Errorf("analytics health failed: %w", err)
	}
	return result, nil
}

func (r *Repository) GetAIUsageSummary(period PeriodConfig) (AIUsageModel, error) {
	var usage AIUsageModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.AIUsageSummaryQuery, period.Interval).Scan(
			&usage.Total,
			&usage.Success,
			&usage.Failure,
			&usage.TotalTokens,
			&usage.AvgLatencyMs,
		)
	})
	if err != nil {
		return usage, fmt.Errorf("analytics ai usage summary failed: %w", err)
	}
	return usage, nil
}

func (r *Repository) GetAIUsageByProvider(period PeriodConfig) ([]AIUsageGroupModel, error) {
	return r.queryAIUsageGroups(queries.AIUsageByProviderQuery, period, "provider")
}

func (r *Repository) GetAIUsageByFunction(period PeriodConfig) ([]AIUsageGroupModel, error) {
	return r.queryAIUsageGroups(queries.AIUsageByFunctionQuery, period, "function")
}

func (r *Repository) queryAIUsageGroups(query string, period PeriodConfig, groupLabel string) ([]AIUsageGroupModel, error) {
	groups := []AIUsageGroupModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(query, period.Interval)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var group AIUsageGroupModel
			if err := rows.Scan(&group.Name, &group.Total, &group.Success, &group.Failure, &group.TotalTokens, &group.AvgLatencyMs); err != nil {
				return err
			}
			groups = append(groups, group)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("analytics ai usage by %s failed: %w", groupLabel, err)
	}
	return groups, nil
}
