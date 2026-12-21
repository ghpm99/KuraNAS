package vacuum

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	"nas-go/api/pkg/tuyacloud"
)

func newFixtureWithSavedMap(t *testing.T) (*serviceFixture, MapDto) {
	t.Helper()
	fixture := newServiceFixture(t)
	liveMap, err := fixture.service.GetMap(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	fixture.clock.advance(time.Hour)
	fixture.service.invalidateMap()
	fixture.cloud.failure = tuyacloud.ErrSubscriptionExpired
	return fixture, liveMap
}

func TestEachCloudFailureServesTheSavedMapWithItsReason(t *testing.T) {
	failures := []error{
		tuyacloud.ErrUnreachable, tuyacloud.ErrCredentialsRejected, tuyacloud.ErrServiceNotAuthorized,
		tuyacloud.ErrSubscriptionExpired, tuyacloud.ErrInvalidResponse,
	}
	for _, failure := range failures {
		t.Run(failure.Error(), func(t *testing.T) {
			fixture, liveMap := newFixtureWithSavedMap(t)
			fixture.cloud.failure = failure

			savedMap, err := fixture.service.GetMap(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if liveMap.CloudFailure != nil || savedMap.CloudFailure == nil || *savedMap.CloudFailure == "" {
				t.Fatalf("unexpected cloud failures: live %v saved %v", liveMap.CloudFailure, savedMap.CloudFailure)
			}
			savedMap.CloudFailure = nil
			if !savedMap.ReadAt.Equal(liveMap.ReadAt) {
				t.Fatalf("read_at must stay the original one: %v", savedMap.ReadAt)
			}
			savedMap.ReadAt = liveMap.ReadAt
			if !reflect.DeepEqual(savedMap, liveMap) {
				t.Fatalf("got %+v, want %+v", savedMap, liveMap)
			}
		})
	}
}

func TestSavedMapDoesNotAskTheCloudAgainForThirtySeconds(t *testing.T) {
	fixture, _ := newFixtureWithSavedMap(t)
	callsBefore := fixture.cloud.calls
	for attempt := 0; attempt < 2; attempt++ {
		if _, err := fixture.service.GetMap(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if fixture.cloud.calls != callsBefore+1 {
		t.Fatalf("got %d cloud reads, want one", fixture.cloud.calls-callsBefore)
	}
}

func TestLiveMapReplacesTheSavedOneWhenTheCloudReturns(t *testing.T) {
	fixture, _ := newFixtureWithSavedMap(t)
	if _, err := fixture.service.GetMap(context.Background()); err != nil {
		t.Fatal(err)
	}
	fixture.cloud.failure = nil
	fixture.cloud.layout.MapID = 888
	fixture.clock.advance(31 * time.Second)

	robotMap, err := fixture.service.GetMap(context.Background())
	if err != nil || robotMap.CloudFailure != nil || robotMap.MapID != 888 {
		t.Fatalf("unexpected map: %+v %v", robotMap, err)
	}
	savedMap, isFound, err := fixture.service.loadSavedMap()
	if err != nil || !isFound || savedMap.Layout.MapID != 888 {
		t.Fatalf("the saved map must be the newest one: %+v %v", savedMap, err)
	}
}

func TestSavedMapKeepsRoomsAndRoomCleaningWorking(t *testing.T) {
	fixture, _ := newFixtureWithSavedMap(t)

	rooms, err := fixture.service.GetRooms(context.Background())
	if err != nil || len(rooms.Items) != 2 {
		t.Fatalf("unexpected rooms: %+v %v", rooms, err)
	}
	if err := fixture.service.CleanRooms(context.Background(), RoomCleaningDto{MapID: testMapID, RoomIDs: []int{1}}); err != nil {
		t.Fatal(err)
	}
	if len(fixture.client.writes) != 1 {
		t.Fatalf("got %d robot commands", len(fixture.client.writes))
	}
}

func TestCloudConnectionTestReportsTheFailureDespiteTheSavedMap(t *testing.T) {
	fixture, _ := newFixtureWithSavedMap(t)

	if err := fixture.service.TestCloudConnection(context.Background()); !errors.Is(err, ErrCloudSubscriptionExpired) {
		t.Fatalf("got %v", err)
	}
}

func TestSavedMapIsNotUsed(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	unexpected := errors.New("boom")
	tests := []struct {
		name    string
		ctx     context.Context
		prepare func(fixture *serviceFixture)
		want    error
	}{
		{"for another robot", context.Background(), func(fixture *serviceFixture) {
			fixture.repository.document = `{"device_id":"another-device"}`
		}, ErrCloudSubscriptionExpired},
		{"when there is none", context.Background(), func(fixture *serviceFixture) { fixture.repository.isSavedMapFound = false }, ErrCloudSubscriptionExpired},
		{"when it cannot be read", context.Background(), func(fixture *serviceFixture) { fixture.repository.savedMapGetErr = unexpected }, ErrCloudSubscriptionExpired},
		{"when it is corrupted", context.Background(), func(fixture *serviceFixture) { fixture.repository.savedMapDocument = "not json" }, ErrCloudSubscriptionExpired},
		{"for an unexpected failure", context.Background(), func(fixture *serviceFixture) { fixture.cloud.failure = unexpected }, unexpected},
		{"when the request was canceled", canceled, func(fixture *serviceFixture) { fixture.cloud.failure = context.Canceled }, ErrCloudUnreachable},
		{"without cloud credentials", context.Background(), func(fixture *serviceFixture) { fixture.repository.isCloudFound = false }, ErrCloudNotConfigured},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture, _ := newFixtureWithSavedMap(t)
			test.prepare(fixture)

			if _, err := fixture.service.GetMap(test.ctx); !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestFailureToSaveTheMapStillShowsIt(t *testing.T) {
	fixture := newServiceFixture(t)
	fixture.repository.savedMapUpsertErr = errors.New("db down")

	if _, err := fixture.service.GetMap(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestMapEndpointSendsTheCloudFailureOfTheSavedMap(t *testing.T) {
	fixture, _ := newFixtureWithSavedMap(t)
	response := perform(newHandlerRouter(fixture.service), http.MethodGet, "/vacuum/map", "")

	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || payload["cloud_failure"] == nil || payload["cloud_failure"] == "" {
		t.Fatalf("unexpected reply: %d %v", response.Code, payload["cloud_failure"])
	}
}
