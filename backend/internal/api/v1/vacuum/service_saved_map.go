package vacuum

import (
	"context"
	"errors"

	"nas-go/api/pkg/applog"
)

var cloudFailuresCoveredBySavedMap = []error{
	ErrCloudUnreachable,
	ErrCloudCredentialsRejected,
	ErrCloudServiceNotAuthorized,
	ErrCloudSubscriptionExpired,
	ErrCloudInvalidResponse,
}

func (s *Service) savedMapAfterFailure(ctx context.Context, deviceID string, readFailure error) (mapSnapshot, error) {
	if ctx.Err() != nil || !isCoveredBySavedMap(readFailure) {
		return mapSnapshot{}, readFailure
	}
	savedMap, isFound, err := s.loadSavedMap()
	if err != nil {
		applog.ErrorWithStack("vacuum: failed to load the saved map", err)
		return mapSnapshot{}, readFailure
	}
	if !isFound || !savedMap.belongsTo(deviceID) {
		return mapSnapshot{}, readFailure
	}

	applog.Warn("vacuum: serving the saved map", "saved_at", savedMap.ReadAt, "error", readFailure.Error())
	snapshot := mapSnapshot{
		layout:       savedMap.Layout,
		readAt:       savedMap.ReadAt,
		checkedAt:    s.now(),
		cloudFailure: readFailure,
	}
	s.storeMap(snapshot)
	return snapshot, nil
}

func isCoveredBySavedMap(readFailure error) bool {
	for _, cloudFailure := range cloudFailuresCoveredBySavedMap {
		if errors.Is(readFailure, cloudFailure) {
			return true
		}
	}
	return false
}

func (s *Service) keepSavedMap(deviceID string, snapshot mapSnapshot) {
	document, err := encodeSavedMap(savedMapState{DeviceID: deviceID, ReadAt: snapshot.readAt, Layout: snapshot.layout})
	if err != nil {
		applog.ErrorWithStack("vacuum: failed to encode the saved map", err)
		return
	}
	if err := s.repository.UpsertSavedMapDocument(document); err != nil {
		applog.ErrorWithStack("vacuum: failed to save the map", err)
	}
}

func (s *Service) loadSavedMap() (savedMapState, bool, error) {
	document, isFound, err := s.repository.GetSavedMapDocument()
	if err != nil || !isFound {
		return savedMapState{}, false, err
	}
	savedMap, err := decodeSavedMap(document)
	if err != nil {
		return savedMapState{}, false, err
	}
	return savedMap, true, nil
}
