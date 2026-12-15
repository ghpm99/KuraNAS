package files

import (
	"database/sql"
	"mime/multipart"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/utils"
	"time"
)

type RepositoryInterface interface {
	GetDbContext() *database.DbContext
	CreateFile(transaction *sql.Tx, file FileModel) (FileModel, error)
	GetFileByID(id int) (FileModel, bool, error)
	GetFilesByNameAndPath(name string, path string, limit int) ([]FileModel, error)
	GetActiveChildrenByParentPath(parentPath string, category FileCategory, childrenSort ChildrenSort, page int, pageSize int) (utils.PaginationResponse[FileModel], error)
	GetActiveFilesByPath(path string, page int, pageSize int) (utils.PaginationResponse[FileModel], error)
	GetActiveFiles(page int, pageSize int) (utils.PaginationResponse[FileModel], error)
	GetFilesByPathPrefix(prefix string, page int, pageSize int) (utils.PaginationResponse[FileModel], error)
	SearchActiveFiles(query FileSearchQuery) (utils.PaginationResponse[FileModel], error)
	GetStarredFiles(page int, pageSize int, listing StarredListing) (utils.PaginationResponse[FileModel], error)
	CountStarredFilesByKind() (StarredCountsDto, error)
	GetRecentlyAccessedFiles(page int, pageSize int) (utils.PaginationResponse[FileModel], error)
	GetRecentlyChangedFiles(page int, pageSize int) (utils.PaginationResponse[FileModel], error)
	GetFileStatByPath(path string) (FileStat, bool, error)
	GetActiveFileByPathOrPhysicalPath(path string) (FileModel, bool, error)
	GetActiveFilesByPaths(paths []string) ([]FileModel, error)
	UpdateFile(transaction *sql.Tx, file FileModel) (bool, error)
	ToggleFileStarred(id int) (bool, error)
	SetFileStarred(id int, isStarred bool) (bool, error)
	SetFilesStarred(ids []int, isStarred bool) ([]int, error)
	UpdateDescendantPaths(transaction *sql.Tx, oldPath string, newPath string) (int64, error)
	MarkDeletedSubtree(transaction *sql.Tx, path string, deletedAt time.Time) (int64, error)
	RestoreSubtree(transaction *sql.Tx, path string) (int64, error)
	DeleteDeletedSubtree(transaction *sql.Tx, path string) (int64, error)
	GetDirectoryContentCounts(parentPaths []string) (map[string]int, error)
	GetFolderStats(descendantPathPrefix string) (FolderStatsDto, error)
	GetDownloadSelectionSummary(fileIds []int) (DownloadSelectionSummary, error)
	GetCountByType(fileType FileType) (int, error)
	GetTotalSpaceUsed() (int, error)
	GetReportSizeByFormat() ([]SizeReportModel, error)
	GetTopFilesBySize(limit int) ([]FileModel, error)
	GetTopFilesBySizePage(page int, pageSize int) (utils.PaginationResponse[FileModel], error)
	GetDuplicateFiles(page int, pageSize int) (utils.PaginationResponse[DuplicateFilesModel], error)
	DeleteFileByID(transaction *sql.Tx, id int) error
}

type ServiceInterface interface {
	CreateFile(fileDto FileDto) (fileDtoResult FileDto, err error)
	DeleteFileRecord(id int) error
	GetFileByNameAndPath(name string, path string) (FileDto, error)
	GetFileById(id int) (FileDto, error)
	GetChildrenByParentPath(parentPath string, category FileCategory, childrenSort ChildrenSort, page int, pageSize int) (utils.PaginationResponse[FileDto], error)
	GetRootNodes() ([]FileDto, error)
	GetFilesByPath(path string, page int, pageSize int) (utils.PaginationResponse[FileDto], error)
	GetActiveFilesPage(page int, pageSize int) (utils.PaginationResponse[FileDto], error)
	GetFilesByPathPrefix(prefix string, page int, pageSize int) (utils.PaginationResponse[FileDto], error)
	SearchFilesByName(params FileSearchParams) (utils.PaginationResponse[FileDto], error)
	GetStarredFiles(page int, pageSize int, listing StarredListing) (utils.PaginationResponse[FileDto], error)
	CountStarredFilesByKind() (StarredCountsDto, error)
	GetRecentlyAccessedFiles(page int, pageSize int) (utils.PaginationResponse[FileDto], error)
	GetRecentlyChangedFiles(page int, pageSize int) (utils.PaginationResponse[FileDto], error)
	GetFileStatByPath(path string) (FileStat, bool, error)
	GetFileLocation(id int) (FileLocationDto, error)
	GetFileAncestors(id int) ([]FileAncestorDto, error)
	GetFolderStats(id int) (FolderStatsDto, error)
	GetDownloadZipSummary(fileIds []int) (DownloadZipSummaryDto, error)
	GetActiveFileByDiskPath(diskPath string) (FileDto, error)
	UpdateFile(file FileDto) (result bool, err error)
	ToggleFileStarred(id int) (bool, error)
	SetFileStarred(id int, isStarred bool) (bool, error)
	SetFilesStarred(ids []int, isStarred bool) ([]int, error)
	ScanDirTask(data string)
	UpdateCheckSum(fileId int) error
	CreateUploadProcessJob(paths []string) (int, error)
	CreateCaptureProcessJob(captureID int) (int, error)
	GetFileThumbnail(fileDto FileDto, width, height int) ([]byte, error)
	GetTotalSpaceUsed() (int, error)
	GetTotalFiles() (int, error)
	GetTotalDirectory() (int, error)
	GetReportSizeByFormat() ([]SizeReportDto, error)
	GetTopFilesBySize(limit int) ([]FileDto, error)
	GetTopFilesBySizePage(page int, pageSize int) (utils.PaginationResponse[FileDto], error)
	GetDuplicateFiles(page int, pageSize int) (DuplicateFileReportDto, error)
	CheckFileExists(fileId int) bool
	CheckFileExistsByPath(path string) bool
	DeleteFile(file FileDto, bySystem bool) error
	RemoveSubtreeFromIndex(path string) error
	RestoreSubtree(path string) error
	PurgeDeletedSubtree(path string) error
	UploadFiles(targetFolderID int, files []*multipart.FileHeader) (UploadFilesResult, error)
	UploadFilesWithOptions(targetFolderID int, files []*multipart.FileHeader, options UploadOptions) (UploadFilesResult, error)
	InitUpload(request UploadInitRequest) (UploadInitResult, error)
	UploadChunk(uploadID string, offset int64, chunk *multipart.FileHeader) (int64, error)
	GetUploadSessionStatus(uploadID string) (UploadSessionStatus, error)
	CancelUpload(uploadID string) error
	CompleteUpload(uploadID string) (UploadCompleteResult, error)
	CreateFolder(parentID *int, name string) (string, error)
	MoveFile(sourceID int, destinationFolderID *int, destinationPath string) (string, error)
	DeleteFileFromDisk(id int, permanent bool) error
	SetTrashBin(trashBin TrashBinInterface)
	SetProcessingStagesReader(reader ProcessingStagesReader)
	RenameFile(id int, newName string) (string, error)
	CopyFile(sourceID int, destinationFolderID *int, destinationPath string, newName string) (string, error)
}

// TrashBinInterface is what the delete flow needs from the trash domain: take
// an absolute path out of the tree, keeping the bytes recoverable. Declared
// here (not imported from trash) so files never depends on the trash package.
type TrashBinInterface interface {
	MoveToTrash(originalPath string, size int64) error
	// MoveToTrashFrom trashes a file whose bytes live at contentPath while its
	// logical identity (restore location) is logicalPath — they differ only for
	// a tiered file, whose bytes are on the cold volume.
	MoveToTrashFrom(logicalPath string, contentPath string, size int64) error
}

type RecentFileRepositoryInterface interface {
	Upsert(ip string, fileID int) error
	Delete(ip string, fileID int) error
	GetByFileID(fileID int) ([]RecentFileModel, error)
}

type RecentFileServiceInterface interface {
	RegisterAccess(ip string, fileID int) error
	DeleteRecentFile(ip string, fileID int) error
	GetRecentAccessByFileID(fileID int) ([]RecentFileDto, error)
}
