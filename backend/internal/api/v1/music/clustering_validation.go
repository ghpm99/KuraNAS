package music

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var (
	errClustersMissing    = errors.New(`result must be an object like {"clusters":[{"name":"...","artists":["..."]}]}`)
	errClusterNameMissing = errors.New("every cluster needs a non-empty name")
)

// ValidateArtistClustersResult accepts only a result that parses into the
// artist clusters contract, so the AI can correct it before it is stored.
func ValidateArtistClustersResult(result json.RawMessage) error {
	parsed, err := parseClusterResponse(string(result))
	if err != nil {
		return fmt.Errorf("%w: %w", errClustersMissing, err)
	}
	if parsed.Clusters == nil {
		return errClustersMissing
	}
	for _, cluster := range parsed.Clusters {
		if strings.TrimSpace(cluster.Name) == "" {
			return errClusterNameMissing
		}
	}
	return nil
}
