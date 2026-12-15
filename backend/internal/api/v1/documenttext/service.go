package documenttext

import (
	"errors"

	"nas-go/api/internal/roots"
	"nas-go/api/pkg/doctext"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"
)

var (
	ErrDocumentNotFound             = errors.New("document not found")
	ErrDocumentTextIndexingDisabled = errors.New("document text indexing is disabled")
	errReindexerUnavailable         = errors.New("document reindexer unavailable")
)

var failureMessageKeyByReason = map[string]string{
	doctext.ErrorCodeBinary:        "ERROR_DOCUMENT_INDEX_BINARY",
	doctext.ErrorCodeTimeout:       "ERROR_DOCUMENT_INDEX_TIMEOUT",
	doctext.ErrorCodeUnreadable:    "ERROR_DOCUMENT_INDEX_UNREADABLE",
	doctext.ErrorCodeExtractFailed: "ERROR_DOCUMENT_INDEX_EXTRACT_FAILED",
}

type Service struct {
	Repository     RepositoryInterface
	Reindexer      ReindexLauncher
	IndexingSwitch DocumentTextIndexingSwitch
}

func NewService(repository RepositoryInterface) ServiceInterface {
	return &Service{Repository: repository}
}

func NewServiceWithReindexer(repository RepositoryInterface, reindexer ReindexLauncher) ServiceInterface {
	return &Service{Repository: repository, Reindexer: reindexer}
}

func NewServiceWithIndexingSwitch(repository RepositoryInterface, reindexer ReindexLauncher, indexingSwitch DocumentTextIndexingSwitch) ServiceInterface {
	return &Service{Repository: repository, Reindexer: reindexer, IndexingSwitch: indexingSwitch}
}

// GetIndexState returns the text indexing state of a document, or
// ErrDocumentNotFound when the file is not an active document.
func (service *Service) GetIndexState(fileID int) (IndexStateDto, error) {
	indexState, isFound, err := service.Repository.FindIndexState(fileID)
	if err != nil {
		return IndexStateDto{}, err
	}
	if !isFound {
		return IndexStateDto{}, ErrDocumentNotFound
	}

	indexStateDto := IndexStateDto{FileID: fileID, State: indexState.State, IndexedBytes: indexState.IndexedBytes}
	if indexState.State == StateNameOnly || indexState.State == StateFailed {
		indexStateDto.Reason = indexState.FailureReason
	}
	if indexState.State == StateFailed {
		indexStateDto.Error = i18n.GetMessage(failureMessageKeyFor(indexState.FailureReason))
	}
	return indexStateDto, nil
}

// GetDocumentText returns the text already extracted by indexing, or
// ErrDocumentNotFound when the file is not an active document.
func (service *Service) GetDocumentText(fileID int) (DocumentTextDto, error) {
	content, isFound, err := service.Repository.FindDocumentText(fileID)
	if err != nil {
		return DocumentTextDto{}, err
	}
	if !isFound {
		return DocumentTextDto{}, ErrDocumentNotFound
	}
	return DocumentTextDto{Text: content.Text, IsPartial: content.IsPartial}, nil
}

func failureMessageKeyFor(failureReason string) string {
	messageKey, isKnownReason := failureMessageKeyByReason[failureReason]
	if !isKnownReason {
		return failureMessageKeyByReason[doctext.ErrorCodeExtractFailed]
	}
	return messageKey
}

// ReindexDocument queues the text indexing of one document and returns the job
// id, ErrDocumentNotFound when the file is not an active document, or
// ErrDocumentTextIndexingDisabled when the indexing preference is off.
func (service *Service) ReindexDocument(fileID int) (int, error) {
	_, isFound, err := service.Repository.FindDocumentForIndexing(fileID)
	if err != nil {
		return 0, err
	}
	if !isFound {
		return 0, ErrDocumentNotFound
	}
	if service.IndexingSwitch != nil && !service.IndexingSwitch.IsDocumentTextIndexingEnabled() {
		return 0, ErrDocumentTextIndexingDisabled
	}
	if service.Reindexer == nil {
		return 0, errReindexerUnavailable
	}
	return service.Reindexer.LaunchDocumentReindex(fileID)
}

// SearchDocuments returns one page of documents matching the query in name or
// content, or ErrFolderNotFound when params.FolderID is not an active folder.
func (service *Service) SearchDocuments(params DocumentSearchParams) (utils.PaginationResponse[DocumentSearchResultDto], error) {
	emptyPage := utils.PaginationResponse[DocumentSearchResultDto]{
		Items:      []DocumentSearchResultDto{},
		Pagination: utils.Pagination{Page: params.Page, PageSize: params.PageSize, HasPrev: params.Page > 1},
	}

	termPatterns, hasTerms := utils.BuildSearchTermPatterns(params.Query)
	if !hasTerms {
		return emptyPage, nil
	}
	folderPrefix, err := service.resolveFolderPrefix(params.FolderID)
	if err != nil {
		return emptyPage, err
	}

	terms := utils.SplitSearchTerms(params.Query)
	matches, err := service.Repository.SearchDocuments(DocumentSearchQuery{
		TermPatterns: termPatterns,
		Terms:        terms,
		Filter:       params.Filter,
		FolderPath:   folderPrefix,
		Limit:        params.PageSize + 1,
		Offset:       utils.CalculateOffset(params.Page, params.PageSize),
	})
	if err != nil {
		return emptyPage, err
	}

	hasNext := len(matches) > params.PageSize
	if hasNext {
		matches = matches[:params.PageSize]
	}

	emptyPage.Items = mapMatches(matches, terms)
	emptyPage.Pagination.HasNext = hasNext
	return emptyPage, nil
}

// CountSearchDocuments returns how many documents SearchDocuments matches
// across all pages, or ErrFolderNotFound when params.FolderID is not an
// active folder.
func (service *Service) CountSearchDocuments(params DocumentSearchCountParams) (DocumentCountDto, error) {
	termPatterns, hasTerms := utils.BuildSearchTermPatterns(params.Query)
	if !hasTerms {
		return DocumentCountDto{}, nil
	}
	folderPrefix, err := service.resolveFolderPrefix(params.FolderID)
	if err != nil {
		return DocumentCountDto{}, err
	}
	total, err := service.Repository.CountSearchDocuments(DocumentSearchCountQuery{
		TermPatterns: termPatterns,
		Filter:       params.Filter,
		FolderPath:   folderPrefix,
	})
	if err != nil {
		return DocumentCountDto{}, err
	}
	return DocumentCountDto{Total: total}, nil
}

func (service *Service) SearchTopDocuments(query string, limit int) ([]DocumentSearchResultDto, error) {
	termPatterns, hasTerms := utils.BuildSearchTermPatterns(query)
	if !hasTerms || limit <= 0 {
		return []DocumentSearchResultDto{}, nil
	}

	terms := utils.SplitSearchTerms(query)
	matches, err := service.Repository.SearchDocuments(DocumentSearchQuery{TermPatterns: termPatterns, Terms: terms, Limit: limit})
	if err != nil {
		return nil, err
	}
	return mapMatches(matches, terms), nil
}

func mapMatches(matches []DocumentMatchModel, terms []string) []DocumentSearchResultDto {
	results := make([]DocumentSearchResultDto, 0, len(matches))
	for _, match := range matches {
		snippet := ""
		if match.HasContentMatch {
			snippet = BuildSnippet(match.ContentWindow, terms)
		}
		results = append(results, DocumentSearchResultDto{
			FileID:     match.FileID,
			Name:       match.Name,
			Path:       roots.ToRelativePath(match.Path),
			ParentPath: roots.ToRelativePath(match.ParentPath),
			Format:     match.Format,
			Size:       match.Size,
			UpdatedAt:  match.UpdatedAt,
			Starred:    match.IsStarred,
			Snippet:    snippet,
			Page:       match.Page,
		})
	}
	return results
}
