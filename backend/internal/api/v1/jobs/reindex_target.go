package jobs

import (
	"path/filepath"
	"strconv"
	"strings"

	"nas-go/api/internal/roots"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
)

const (
	reindexAllRootsKey     = "all"
	reindexRootKeyPrefix   = "root:"
	reindexFolderKeyPrefix = "folder:"
	allRootsTargetLabelKey = "JOB_TARGET_ALL_ROOTS"
)

func reindexTargetLabel(reindexKey string, folderPaths map[int]string) string {
	if reindexKey == reindexAllRootsKey {
		return i18n.GetMessage(allRootsTargetLabelKey)
	}
	if rootID, isRootKey := parseReindexID(reindexKey, reindexRootKeyPrefix); isRootKey {
		return enabledRootLabelByID(rootID)
	}
	if folderID, isFolderKey := parseReindexID(reindexKey, reindexFolderKeyPrefix); isFolderKey {
		return relativeFolderLabel(folderPaths[folderID])
	}
	return ""
}

func parseReindexID(reindexKey string, prefix string) (int, bool) {
	rawID, hasPrefix := strings.CutPrefix(reindexKey, prefix)
	if !hasPrefix {
		return 0, false
	}
	parsedID, err := strconv.Atoi(rawID)
	if err != nil || parsedID <= 0 {
		return 0, false
	}
	return parsedID, true
}

func enabledRootLabelByID(rootID int) string {
	for _, enabledRoot := range roots.Enabled() {
		if enabledRoot.ID == rootID {
			return enabledRoot.Label
		}
	}
	return ""
}

func rootLabelOrLastSegment(rootPath string) string {
	cleanedPath := filepath.Clean(rootPath)
	for _, enabledRoot := range roots.Enabled() {
		if enabledRoot.Path == cleanedPath && enabledRoot.Label != "" {
			return enabledRoot.Label
		}
	}
	return filepath.Base(cleanedPath)
}

func relativeFolderLabel(folderPath string) string {
	if folderPath == "" {
		return ""
	}
	return roots.ToRelativePath(folderPath)
}

func reindexFolderIDs(reindexKeys []string) []int {
	folderIDs := []int{}
	seenFolderIDs := map[int]bool{}
	for _, reindexKey := range reindexKeys {
		folderID, isFolderKey := parseReindexID(reindexKey, reindexFolderKeyPrefix)
		if !isFolderKey || seenFolderIDs[folderID] {
			continue
		}
		seenFolderIDs[folderID] = true
		folderIDs = append(folderIDs, folderID)
	}
	return folderIDs
}

func (s *Service) resolveReindexFolderPaths(jobModels []JobModel) map[int]string {
	reindexKeys := make([]string, 0, len(jobModels))
	for _, jobModel := range jobModels {
		scope, err := decodeJSONMap(jobModel.Scope)
		if err != nil {
			continue
		}
		reindexKeys = append(reindexKeys, scopeText(scope, "reindex_key"))
	}

	folderIDs := reindexFolderIDs(reindexKeys)
	if len(folderIDs) == 0 || s.FolderPaths == nil {
		return map[int]string{}
	}
	folderPaths, err := s.FolderPaths.GetPathsByFileIDs(folderIDs)
	if err != nil {
		applog.Warn("jobs: reindex folder targets unresolved", "folder_ids", folderIDs, "error", err)
		return map[int]string{}
	}
	return folderPaths
}
