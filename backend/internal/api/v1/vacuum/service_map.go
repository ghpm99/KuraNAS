package vacuum

import (
	"context"
	"errors"
	"fmt"

	"nas-go/api/pkg/tuyacloud"
)

func (s *Service) GetMap(ctx context.Context) (MapDto, error) {
	snapshot, err := s.currentMap(ctx)
	if err != nil {
		return MapDto{}, err
	}
	return newMapDto(snapshot), nil
}

func (s *Service) currentMap(ctx context.Context) (mapSnapshot, error) {
	s.mapMutex.Lock()
	defer s.mapMutex.Unlock()

	if cached := s.cachedMap(); cached.isFreshAt(s.now()) {
		return cached, nil
	}
	source, err := s.loadMapSource()
	if err != nil {
		return mapSnapshot{}, err
	}
	snapshot, err := s.readCloudMap(ctx, source)
	if err != nil {
		return s.savedMapAfterFailure(ctx, source.deviceID, err)
	}
	return snapshot, nil
}

func (s *Service) mapWithID(ctx context.Context, mapID int64) (mapSnapshot, error) {
	snapshot, err := s.currentMap(ctx)
	if err != nil {
		return mapSnapshot{}, err
	}
	if snapshot.layout.MapID != mapID {
		return mapSnapshot{}, fmt.Errorf("%w: sent %d, robot has %d", ErrMapChanged, mapID, snapshot.layout.MapID)
	}
	return snapshot, nil
}

type mapSource struct {
	credentials tuyacloud.Credentials
	deviceID    string
}

func (s *Service) loadMapSource() (mapSource, error) {
	cloudSettings, err := s.loadCloudSettings()
	if err != nil {
		return mapSource{}, err
	}
	if !cloudSettings.isConfigured() {
		return mapSource{}, ErrCloudNotConfigured
	}
	robotSettings, err := s.loadSettings()
	if err != nil {
		return mapSource{}, err
	}
	if robotSettings.DeviceID == "" {
		return mapSource{}, ErrNotConfigured
	}
	return mapSource{credentials: cloudSettings.toCredentials(), deviceID: robotSettings.DeviceID}, nil
}

func (s *Service) readCloudMap(ctx context.Context, source mapSource) (mapSnapshot, error) {
	layout, err := s.cloudClient.ReadMapLayout(ctx, source.credentials, source.deviceID)
	if err != nil {
		return mapSnapshot{}, translateCloudError(err)
	}

	readAt := s.now()
	snapshot := mapSnapshot{layout: layout, readAt: readAt, checkedAt: readAt}
	s.storeMap(snapshot)
	s.keepSavedMap(source.deviceID, snapshot)
	return snapshot, nil
}

func (s *Service) cachedMap() mapSnapshot {
	s.sharedStateMutex.Lock()
	defer s.sharedStateMutex.Unlock()
	return s.mapCache
}

func (s *Service) storeMap(snapshot mapSnapshot) {
	s.sharedStateMutex.Lock()
	defer s.sharedStateMutex.Unlock()
	s.mapCache = snapshot
}

func (s *Service) invalidateMap() {
	s.storeMap(mapSnapshot{})
}

func translateCloudError(cloudErr error) error {
	switch {
	case errors.Is(cloudErr, tuyacloud.ErrServiceNotAuthorized):
		return fmt.Errorf("%w: %w", ErrCloudServiceNotAuthorized, cloudErr)
	case errors.Is(cloudErr, tuyacloud.ErrSubscriptionExpired):
		return fmt.Errorf("%w: %w", ErrCloudSubscriptionExpired, cloudErr)
	case errors.Is(cloudErr, tuyacloud.ErrCredentialsRejected), errors.Is(cloudErr, tuyacloud.ErrUnknownRegion):
		return fmt.Errorf("%w: %w", ErrCloudCredentialsRejected, cloudErr)
	case errors.Is(cloudErr, tuyacloud.ErrInvalidResponse):
		return fmt.Errorf("%w: %w", ErrCloudInvalidResponse, cloudErr)
	case errors.Is(cloudErr, tuyacloud.ErrUnreachable),
		errors.Is(cloudErr, context.DeadlineExceeded),
		errors.Is(cloudErr, context.Canceled):
		return fmt.Errorf("%w: %w", ErrCloudUnreachable, cloudErr)
	default:
		return cloudErr
	}
}
