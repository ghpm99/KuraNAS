package documenttext

import "nas-go/api/pkg/utils"

type RepositoryInterface interface {
	ListPendingIndexing(afterFileID int, limit int) ([]PendingDocument, error)
	UpsertDocumentText(documentText DocumentTextModel) error
	SearchDocuments(query DocumentSearchQuery) ([]DocumentMatchModel, error)
	CountSearchDocuments(query DocumentSearchCountQuery) (int, error)
	FindDocumentForIndexing(fileID int) (PendingDocument, bool, error)
	FindIndexState(fileID int) (IndexStateModel, bool, error)
	FindDocumentText(fileID int) (DocumentTextContentModel, bool, error)
	ListDocuments(query DocumentListQuery) (utils.PaginationResponse[DocumentListItemModel], error)
	CountDocuments(filter DocumentFilter, folderPathPrefix string) (int, error)
	FindActiveFolderPath(folderID int) (path string, isFound bool, err error)
}

type ReindexLauncher interface {
	LaunchDocumentReindex(fileID int) (jobID int, err error)
}

type DocumentTextIndexingSwitch interface {
	IsDocumentTextIndexingEnabled() bool
}

type ServiceInterface interface {
	SearchDocuments(params DocumentSearchParams) (utils.PaginationResponse[DocumentSearchResultDto], error)
	CountSearchDocuments(params DocumentSearchCountParams) (DocumentCountDto, error)
	SearchTopDocuments(query string, limit int) ([]DocumentSearchResultDto, error)
	GetIndexState(fileID int) (IndexStateDto, error)
	ReindexDocument(fileID int) (int, error)
	GetDocumentText(fileID int) (DocumentTextDto, error)
	ListDocuments(params DocumentListParams) (utils.PaginationResponse[DocumentItemDto], error)
	CountDocuments(filter DocumentFilter, folderID int) (DocumentCountDto, error)
}
