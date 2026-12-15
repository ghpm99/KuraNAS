package files

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	maxZipDownloadIds       = 1000
	zipDescendantsPageSize  = 500
	zipArchiveContentType   = "application/zip"
	zipDownloadNameTemplate = "kuranas-%s.zip"
	zipDownloadTimeLayout   = "20060102-1504"
)

var errZipEntryNotRegularFile = errors.New("not a readable regular file")

type zipArchiveWriter struct {
	archive        *zip.Writer
	usedEntryName  map[string]bool
	skippedEntries []string
}

func (handler *Handler) DownloadZipHandler(c *gin.Context) {
	fileIds, isValid := parseDownloadIds(c)
	if !isValid {
		return
	}

	selectedFiles := make([]FileDto, 0, len(fileIds))
	for _, fileId := range fileIds {
		file, err := handler.service.GetFileById(fileId)
		if err != nil {
			respondFileLookupError(c, err)
			return
		}
		if file.DeletedAt.HasValue {
			c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_FILE_NOT_FOUND")})
			return
		}
		selectedFiles = append(selectedFiles, file)
	}

	archiveName := fmt.Sprintf(zipDownloadNameTemplate, time.Now().Format(zipDownloadTimeLayout))
	writer := beginZipResponse(c, archiveName)
	if err := handler.addSelectionToZip(writer, selectedFiles); err != nil {
		abortZipStream(c, err)
		return
	}
	finishZipStream(c, writer)
}

func (handler *Handler) addSelectionToZip(writer *zipArchiveWriter, selectedFiles []FileDto) error {
	for _, file := range selectedFiles {
		if err := handler.addSelectedItemToZip(writer, file); err != nil {
			return err
		}
	}
	return nil
}

func (handler *Handler) addSelectedItemToZip(writer *zipArchiveWriter, file FileDto) error {
	if file.Type != Directory {
		return writer.addFile(file, file.Name)
	}
	folderEntryPrefix := file.Name + "/"
	if err := writer.addFolderEntry(folderEntryPrefix); err != nil {
		return err
	}
	return handler.addFolderToZip(writer, file, folderEntryPrefix)
}

func (handler *Handler) streamFolderAsZip(c *gin.Context, folder FileDto) {
	writer := beginZipResponse(c, folder.Name+".zip")
	if err := handler.addFolderToZip(writer, folder, ""); err != nil {
		abortZipStream(c, err)
		return
	}
	finishZipStream(c, writer)
}

func finishZipStream(c *gin.Context, writer *zipArchiveWriter) {
	if err := writer.addSkippedEntriesReport(); err != nil {
		abortZipStream(c, err)
		return
	}
	if err := writer.archive.Close(); err != nil {
		logTransferServerError(c, "files: zip close failed", err)
	}
}

func abortZipStream(c *gin.Context, err error) {
	logTransferServerError(c, "files: zip stream aborted", err)
	closeConnectionWithoutFinishingResponse(c)
}

func closeConnectionWithoutFinishingResponse(c *gin.Context) {
	unwrapper, canUnwrap := c.Writer.(interface{ Unwrap() http.ResponseWriter })
	if !canUnwrap {
		return
	}
	hijacker, canHijack := unwrapper.Unwrap().(http.Hijacker)
	if !canHijack {
		return
	}
	connection, _, err := hijacker.Hijack()
	if err != nil {
		return
	}
	connection.Close()
}

func beginZipResponse(c *gin.Context, archiveName string) *zipArchiveWriter {
	c.Header("Content-Type", zipArchiveContentType)
	c.Header("Content-Disposition", buildAttachmentDisposition(archiveName))
	c.Status(http.StatusOK)
	return &zipArchiveWriter{
		archive:       zip.NewWriter(c.Writer),
		usedEntryName: map[string]bool{},
	}
}

func parseDownloadIds(c *gin.Context) ([]int, bool) {
	rawIds := make([]string, 0)
	for _, queryValue := range c.QueryArray("ids") {
		rawIds = append(rawIds, strings.Split(queryValue, ",")...)
	}

	seenIds := map[int]bool{}
	fileIds := make([]int, 0, len(rawIds))
	for _, rawId := range rawIds {
		rawId = strings.TrimSpace(rawId)
		if rawId == "" {
			continue
		}
		fileId, err := strconv.Atoi(rawId)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
			return nil, false
		}
		if seenIds[fileId] {
			continue
		}
		seenIds[fileId] = true
		fileIds = append(fileIds, fileId)
	}

	if len(fileIds) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return nil, false
	}
	if len(fileIds) > maxZipDownloadIds {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.Translate("ERROR_DOWNLOAD_TOO_MANY_ITEMS", maxZipDownloadIds)})
		return nil, false
	}
	return fileIds, true
}

func (handler *Handler) addFolderToZip(writer *zipArchiveWriter, folder FileDto, entryPrefix string) error {
	folderPrefix := folder.Path + string(filepath.Separator)

	for page := 1; ; page++ {
		descendants, err := handler.service.GetFilesByPathPrefix(folderPrefix, page, zipDescendantsPageSize)
		if err != nil {
			return fmt.Errorf("list folder %s: %w", folder.Path, err)
		}

		for _, descendant := range descendants.Items {
			if err := writer.addDescendant(descendant, folderPrefix, entryPrefix); err != nil {
				return err
			}
		}

		if !descendants.Pagination.HasNext {
			return nil
		}
	}
}

func (writer *zipArchiveWriter) addDescendant(descendant FileDto, folderPrefix string, entryPrefix string) error {
	if descendant.DeletedAt.HasValue || !strings.HasPrefix(descendant.Path, folderPrefix) {
		return nil
	}
	relativePath := filepath.ToSlash(strings.TrimPrefix(descendant.Path, folderPrefix))
	if descendant.Type == Directory {
		return writer.addFolderEntry(entryPrefix + relativePath + "/")
	}
	if descendant.Type != File {
		return nil
	}
	return writer.addFile(descendant, entryPrefix+relativePath)
}

func (writer *zipArchiveWriter) addFolderEntry(entryName string) error {
	if writer.usedEntryName[entryName] {
		return nil
	}
	writer.usedEntryName[entryName] = true
	_, err := writer.archive.CreateHeader(&zip.FileHeader{Name: entryName, Method: zip.Store})
	if err != nil {
		return fmt.Errorf("create folder entry %s: %w", entryName, err)
	}
	return nil
}

func (writer *zipArchiveWriter) addFile(file FileDto, entryName string) error {
	content, err := os.Open(file.ResolveContentPath())
	if err != nil {
		writer.skipEntry(file, err)
		return nil
	}
	defer content.Close()

	contentInfo, err := content.Stat()
	if err != nil || !contentInfo.Mode().IsRegular() {
		writer.skipEntry(file, errZipEntryNotRegularFile)
		return nil
	}

	entryWriter, err := writer.archive.CreateHeader(&zip.FileHeader{
		Name:     writer.uniqueEntryName(entryName),
		Method:   zip.Store,
		Modified: contentInfo.ModTime(),
	})
	if err != nil {
		return fmt.Errorf("create entry %s: %w", file.Path, err)
	}
	if _, err := io.Copy(entryWriter, content); err != nil {
		return fmt.Errorf("copy entry %s: %w", file.Path, err)
	}
	return nil
}

func (writer *zipArchiveWriter) skipEntry(file FileDto, cause error) {
	applog.Warn("files: zip entry skipped, content unreadable", "path", file.Path, "error", cause.Error())
	writer.skippedEntries = append(writer.skippedEntries, file.Path)
}

func (writer *zipArchiveWriter) addSkippedEntriesReport() error {
	if len(writer.skippedEntries) == 0 {
		return nil
	}
	reportLines := append([]string{i18n.GetMessage("ZIP_SKIPPED_ENTRIES_HEADER"), ""}, writer.skippedEntries...)
	entryWriter, err := writer.archive.CreateHeader(&zip.FileHeader{
		Name:     writer.uniqueEntryName(i18n.GetMessage("ZIP_SKIPPED_ENTRIES_FILE_NAME")),
		Method:   zip.Deflate,
		Modified: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("create skipped entries report: %w", err)
	}
	_, err = io.WriteString(entryWriter, strings.Join(reportLines, "\n")+"\n")
	return err
}

func (writer *zipArchiveWriter) uniqueEntryName(entryName string) string {
	if !writer.usedEntryName[entryName] {
		writer.usedEntryName[entryName] = true
		return entryName
	}

	extension := filepath.Ext(entryName)
	baseName := strings.TrimSuffix(entryName, extension)
	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s (%d)%s", baseName, suffix, extension)
		if !writer.usedEntryName[candidate] {
			writer.usedEntryName[candidate] = true
			return candidate
		}
	}
}
