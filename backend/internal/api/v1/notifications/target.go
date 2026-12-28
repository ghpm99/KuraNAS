package notifications

import (
	"errors"
	"strconv"
)

var ErrInvalidNotificationTarget = errors.New("invalid notification target")

type NotificationTargetType string

const (
	NotificationTargetFile           NotificationTargetType = "file"
	NotificationTargetJob            NotificationTargetType = "job"
	NotificationTargetCapture        NotificationTargetType = "capture"
	NotificationTargetIngestDownload NotificationTargetType = "ingest_download"
	NotificationTargetTakeoutImport  NotificationTargetType = "takeout_import"
	NotificationTargetEmailAccount   NotificationTargetType = "email_account"
	NotificationTargetEmailMessage   NotificationTargetType = "email_message"
	NotificationTargetScreen         NotificationTargetType = "screen"
)

type NotificationScreenID string

const (
	NotificationScreenBackup       NotificationScreenID = "backup"
	NotificationScreenTiering      NotificationScreenID = "tiering"
	NotificationScreenIndexing     NotificationScreenID = "indexing"
	NotificationScreenTrash        NotificationScreenID = "trash"
	NotificationScreenUpdate       NotificationScreenID = "update"
	NotificationScreenAutoShutdown NotificationScreenID = "auto_shutdown"
	NotificationScreenYtdlp        NotificationScreenID = "ytdlp"

	NotificationScreenSystemMonitor NotificationScreenID = "system_monitor"
)

var entityTargetTypes = map[NotificationTargetType]bool{
	NotificationTargetFile:           true,
	NotificationTargetJob:            true,
	NotificationTargetCapture:        true,
	NotificationTargetIngestDownload: true,
	NotificationTargetTakeoutImport:  true,
	NotificationTargetEmailAccount:   true,
	NotificationTargetEmailMessage:   true,
}

var screenIDs = map[NotificationScreenID]bool{
	NotificationScreenBackup:       true,
	NotificationScreenTiering:      true,
	NotificationScreenIndexing:     true,
	NotificationScreenTrash:        true,
	NotificationScreenUpdate:       true,
	NotificationScreenAutoShutdown: true,
	NotificationScreenYtdlp:        true,

	NotificationScreenSystemMonitor: true,
}

// NotificationTarget is where a notification leads the user. It can only be
// built through NewEntityTarget or NewScreenTarget, which reject unknown values.
type NotificationTarget struct {
	targetType NotificationTargetType
	targetID   string
}

// NewEntityTarget builds a target pointing to an entity of the given type.
// It returns ErrInvalidNotificationTarget for the screen type, an unknown type or an empty id.
func NewEntityTarget(targetType NotificationTargetType, entityID string) (NotificationTarget, error) {
	if !entityTargetTypes[targetType] || entityID == "" {
		return NotificationTarget{}, ErrInvalidNotificationTarget
	}
	return NotificationTarget{targetType: targetType, targetID: entityID}, nil
}

// EntityTargetForID returns a target for a numeric entity id, or nil when
// the id is not positive or the target type is not an entity type. Emitters
// use it so a missing id never blocks the notification.
func EntityTargetForID(targetType NotificationTargetType, entityID int) *NotificationTarget {
	if entityID <= 0 {
		return nil
	}
	target, err := NewEntityTarget(targetType, strconv.Itoa(entityID))
	if err != nil {
		return nil
	}
	return &target
}

// NewScreenTarget builds a target pointing to a settings section.
// It returns ErrInvalidNotificationTarget for an unknown screen id.
func NewScreenTarget(screenID NotificationScreenID) (NotificationTarget, error) {
	if !screenIDs[screenID] {
		return NotificationTarget{}, ErrInvalidNotificationTarget
	}
	return NotificationTarget{targetType: NotificationTargetScreen, targetID: string(screenID)}, nil
}

// ScreenTargetOrNil returns a screen target, or nil when the screen id is
// unknown, so an emitter never loses a notification over a bad destination.
func ScreenTargetOrNil(screenID NotificationScreenID) *NotificationTarget {
	target, err := NewScreenTarget(screenID)
	if err != nil {
		return nil
	}
	return &target
}

func (target NotificationTarget) isValid() bool {
	if target.targetType == NotificationTargetScreen {
		return screenIDs[NotificationScreenID(target.targetID)]
	}
	return entityTargetTypes[target.targetType] && target.targetID != ""
}

// Type returns the target type, or an empty string for a zero-value target.
func (target NotificationTarget) Type() NotificationTargetType {
	return target.targetType
}

// ID returns the entity id or screen id the target points to.
func (target NotificationTarget) ID() string {
	return target.targetID
}
