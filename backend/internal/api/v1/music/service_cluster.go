package music

import (
	"context"
	"database/sql"
	"log"
	"sort"
	"strings"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/prompts"
)

// RebuildAIClusters regenerates the AI-curated playlists from the music library.
// It clusters only artists not seen before (incremental, so the model is asked
// about each artist once), persists the artist -> category mapping, prunes
// artists that left the library, and materializes one real, flagged playlist per
// category. Safe to call repeatedly: a run with no new artists only refreshes
// track membership of the existing playlists.
func (s *Service) RebuildAIClusters(ctx context.Context) error {
	inputs, err := s.Repository.GetArtistClusterInputs()
	if err != nil {
		return err
	}

	persisted, err := s.Repository.GetArtistClusters()
	if err != nil {
		return err
	}

	knownKeys := make(map[string]bool, len(inputs))
	for _, item := range inputs {
		knownKeys[item.Key] = true
	}

	// Seed the mapping with persisted assignments that still exist in the
	// library; the rest are stale and get pruned later.
	mapping := make(map[string]string, len(persisted))
	for _, cluster := range persisted {
		if knownKeys[cluster.ArtistKey] {
			mapping[cluster.ArtistKey] = cluster.ClusterName
		}
	}

	unclustered := make([]artistClusterInput, 0)
	for _, item := range inputs {
		if _, ok := mapping[item.Key]; !ok {
			unclustered = append(unclustered, item)
		}
	}

	if len(unclustered) > 0 && s.AIService != nil {
		assignments := s.clusterArtists(ctx, unclustered, distinctClusterNames(mapping))
		if err := s.persistAssignments(assignments); err != nil {
			return err
		}
		for _, assignment := range assignments {
			mapping[assignment.ArtistKey] = assignment.ClusterName
		}
	}

	if len(mapping) == 0 {
		return nil
	}

	if err := s.pruneArtistClusters(mapping); err != nil {
		return err
	}

	return s.materializeClusterPlaylists(mapping)
}

// clusterArtists asks the model about every batch of unclustered artists in a
// single AI batch, all seeded with the category names already in use. A failed
// batch is logged and skipped; its artists simply retry on the next run.
func (s *Service) clusterArtists(ctx context.Context, unclustered []artistClusterInput, existingNames []string) []clusterAssignment {
	artistBatches := batchArtists(unclustered, defaultArtistClusterBatchSize)
	clusterRequests := make([]ai.Request, len(artistBatches))
	for position, artistBatch := range artistBatches {
		clusterRequests[position] = artistClusterRequest(artistBatch, existingNames)
	}

	assignments := make([]clusterAssignment, 0, len(unclustered))
	for position, outcome := range s.executeClusterRequests(ctx, clusterRequests) {
		batchAssignments, err := assignmentsFromOutcome(artistBatches[position], outcome)
		if err != nil {
			log.Printf("AI artist clustering batch failed: %v\n", err)
			continue
		}
		assignments = append(assignments, batchAssignments...)
	}
	return assignments
}

func (s *Service) executeClusterRequests(ctx context.Context, clusterRequests []ai.Request) []ai.BatchResult {
	if batchService, supportsBatch := s.AIService.(ai.BatchServiceInterface); supportsBatch {
		return batchService.ExecuteBatch(ctx, clusterRequests)
	}
	outcomes := make([]ai.BatchResult, len(clusterRequests))
	for position, clusterRequest := range clusterRequests {
		outcomes[position].Response, outcomes[position].Err = s.AIService.Execute(ctx, clusterRequest)
	}
	return outcomes
}

func artistClusterRequest(artistBatch []artistClusterInput, existingNames []string) ai.Request {
	return ai.Request{
		TaskType:     ai.TaskClassification,
		Function:     ai.FunctionMusicArtistClusters,
		SystemPrompt: prompts.MusicArtistClustersSystemPrompt(),
		Prompt: prompts.MusicArtistClustersUserPrompt(
			defaultMaxNewClustersPerBatch,
			formatExistingClusters(existingNames),
			formatArtistsForPrompt(artistBatch),
		),
		MaxTokens:   800,
		Temperature: 0.2,
	}
}

func assignmentsFromOutcome(artistBatch []artistClusterInput, outcome ai.BatchResult) ([]clusterAssignment, error) {
	if outcome.Err != nil {
		return nil, outcome.Err
	}
	parsed, err := parseClusterResponse(outcome.Response.Content)
	if err != nil {
		return nil, err
	}
	return assignBatchClusters(artistBatch, parsed), nil
}

func (s *Service) persistAssignments(assignments []clusterAssignment) error {
	if len(assignments) == 0 {
		return nil
	}

	return s.withTransaction(func(tx *sql.Tx) error {
		for _, assignment := range assignments {
			if err := s.Repository.UpsertArtistCluster(tx, ArtistClusterModel{
				ArtistKey:   assignment.ArtistKey,
				Artist:      assignment.Artist,
				ClusterName: assignment.ClusterName,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) pruneArtistClusters(mapping map[string]string) error {
	keys := make([]string, 0, len(mapping))
	for key := range mapping {
		keys = append(keys, key)
	}

	return s.withTransaction(func(tx *sql.Tx) error {
		return s.Repository.DeleteArtistClustersExcept(tx, keys)
	})
}

// materializeClusterPlaylists projects the artist -> category mapping onto real
// playlist rows: it creates a flagged playlist per category, refreshes its
// tracks, and deletes AI playlists whose category no longer exists.
func (s *Service) materializeClusterPlaylists(mapping map[string]string) error {
	clusterTracks, err := s.loadClusterTrackIDs(mapping)
	if err != nil {
		return err
	}

	existingPlaylists, err := s.Repository.GetAIPlaylists()
	if err != nil {
		return err
	}

	byName := make(map[string]PlaylistModel, len(existingPlaylists))
	for _, playlist := range existingPlaylists {
		byName[strings.ToLower(playlist.Name)] = playlist
	}

	names := make([]string, 0, len(clusterTracks))
	for name := range clusterTracks {
		names = append(names, name)
	}
	sort.Strings(names)

	wanted := make(map[string]bool, len(names))

	return s.withTransaction(func(tx *sql.Tx) error {
		for _, name := range names {
			wanted[strings.ToLower(name)] = true

			playlist, ok := byName[strings.ToLower(name)]
			if !ok {
				created, createErr := s.Repository.CreateAIPlaylist(tx, name, "")
				if createErr != nil {
					return createErr
				}
				playlist = created
			}

			if err := s.Repository.ReplacePlaylistTracks(tx, playlist.ID, clusterTracks[name]); err != nil {
				return err
			}
		}

		for _, playlist := range existingPlaylists {
			if wanted[strings.ToLower(playlist.Name)] {
				continue
			}
			if err := s.Repository.DeletePlaylist(tx, playlist.ID); err != nil {
				return err
			}
		}

		return nil
	})
}

// distinctClusterNames lists the unique category names currently in the mapping,
// sorted for stable prompts.
func distinctClusterNames(mapping map[string]string) []string {
	seen := map[string]bool{}
	names := make([]string, 0, len(mapping))
	for _, name := range mapping {
		trimmed := normalizeText(name)
		if trimmed == "" || seen[strings.ToLower(trimmed)] {
			continue
		}
		seen[strings.ToLower(trimmed)] = true
		names = append(names, trimmed)
	}
	sort.Strings(names)
	return names
}

func groupArtistKeysByClusterName(mapping map[string]string) map[string][]string {
	artistKeysByCluster := map[string][]string{}
	for artistKey, clusterName := range mapping {
		normalizedName := normalizeText(clusterName)
		if normalizedName == "" {
			continue
		}
		artistKeysByCluster[normalizedName] = append(artistKeysByCluster[normalizedName], artistKey)
	}
	return artistKeysByCluster
}

func (s *Service) loadClusterTrackIDs(mapping map[string]string) (map[string][]int, error) {
	trackIDsByCluster := map[string][]int{}
	for clusterName, artistKeys := range groupArtistKeysByClusterName(mapping) {
		fileIDs, err := s.Repository.GetLibraryFileIDsByArtistKeys(artistKeys)
		if err != nil {
			return nil, err
		}
		trackIDsByCluster[clusterName] = uniqueFileIDs(fileIDs)
	}
	return trackIDsByCluster, nil
}

func uniqueFileIDs(fileIDs []int) []int {
	uniqueIDs := make([]int, 0, len(fileIDs))
	seenIDs := map[int]bool{}
	for _, fileID := range fileIDs {
		if seenIDs[fileID] {
			continue
		}
		seenIDs[fileID] = true
		uniqueIDs = append(uniqueIDs, fileID)
	}
	return uniqueIDs
}
