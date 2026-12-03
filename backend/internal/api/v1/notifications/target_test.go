package notifications

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestNewEntityTargetRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name       string
		targetType NotificationTargetType
		entityID   string
	}{
		{"unknown type", NotificationTargetType("arbitrary"), "1"},
		{"screen type", NotificationTargetScreen, "backup"},
		{"empty id", NotificationTargetFile, ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := NewEntityTarget(testCase.targetType, testCase.entityID); !errors.Is(err, ErrInvalidNotificationTarget) {
				t.Fatalf("expected ErrInvalidNotificationTarget, got %v", err)
			}
		})
	}
}

func TestNewScreenTargetValidatesScreenID(t *testing.T) {
	if _, err := NewScreenTarget(NotificationScreenID("settings")); !errors.Is(err, ErrInvalidNotificationTarget) {
		t.Fatalf("expected ErrInvalidNotificationTarget, got %v", err)
	}
	target, err := NewScreenTarget(NotificationScreenBackup)
	if err != nil || target.targetType != NotificationTargetScreen || target.targetID != "backup" {
		t.Fatalf("unexpected screen target %+v err %v", target, err)
	}
}

func TestGroupOrCreateRejectsZeroValueTarget(t *testing.T) {
	service := NewService(nil)
	_, err := service.GroupOrCreate(CreateNotificationDto{Type: "info", Title: "t", Target: &NotificationTarget{}})
	if !errors.Is(err, ErrInvalidNotificationTarget) {
		t.Fatalf("expected ErrInvalidNotificationTarget, got %v", err)
	}
}

func TestNotificationDtoJSONHasNullTargetKeysWhenAbsent(t *testing.T) {
	payload, err := json.Marshal(toDto(NotificationModel{ID: 1, Type: "info"}))
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"target_type", "target_id"} {
		value, present := decoded[key]
		if !present || value != nil {
			t.Fatalf("expected %s present and null, got %v (present=%v)", key, value, present)
		}
	}
}

func TestEntityTargetForIDBuildsTargetOnlyForPositiveIDs(t *testing.T) {
	target := EntityTargetForID(NotificationTargetCapture, 42)
	if target == nil || target.targetType != NotificationTargetCapture || target.targetID != "42" {
		t.Fatalf("expected capture target 42, got %+v", target)
	}
	if EntityTargetForID(NotificationTargetCapture, 0) != nil {
		t.Fatal("expected nil target for id 0")
	}
	if EntityTargetForID(NotificationTargetScreen, 7) != nil {
		t.Fatal("expected nil target for a non-entity target type")
	}
}
