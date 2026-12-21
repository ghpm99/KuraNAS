package vacuum

import (
	"encoding/json"
	"time"

	"nas-go/api/pkg/tuyacloud"
)

type savedMapState struct {
	DeviceID string              `json:"device_id"`
	ReadAt   time.Time           `json:"read_at"`
	Layout   tuyacloud.MapLayout `json:"layout"`
}

func (s savedMapState) belongsTo(deviceID string) bool {
	return s.DeviceID == deviceID
}

func decodeSavedMap(document string) (savedMapState, error) {
	var savedMap savedMapState
	if err := json.Unmarshal([]byte(document), &savedMap); err != nil {
		return savedMapState{}, err
	}
	return savedMap, nil
}

func encodeSavedMap(savedMap savedMapState) (string, error) {
	document, err := json.Marshal(savedMap)
	if err != nil {
		return "", err
	}
	return string(document), nil
}
