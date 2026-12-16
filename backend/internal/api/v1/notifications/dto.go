package notifications

import (
	"encoding/json"
	"time"

	"nas-go/api/pkg/utils"
)

type NotificationDto struct {
	ID         int       `json:"id"`
	Type       string    `json:"type"`
	Title      string    `json:"title"`
	Message    string    `json:"message"`
	Metadata   any       `json:"metadata,omitempty"`
	IsRead     bool      `json:"is_read"`
	CreatedAt  time.Time `json:"created_at"`
	GroupKey   string    `json:"group_key,omitempty"`
	GroupCount int       `json:"group_count"`
	IsGrouped  bool      `json:"is_grouped"`
	TargetType *string   `json:"target_type"`
	TargetID   *string   `json:"target_id"`
}

type NotificationCursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        int       `json:"id"`
}

type NotificationListDto struct {
	Items      []NotificationDto   `json:"items"`
	Pagination utils.Pagination    `json:"pagination"`
	NextCursor *NotificationCursor `json:"next_cursor"`
}

func toNotificationListDto(page utils.PaginationResponse[NotificationDto]) NotificationListDto {
	list := NotificationListDto{Items: page.Items, Pagination: page.Pagination}
	if !page.Pagination.HasNext || len(page.Items) == 0 {
		return list
	}

	lastItem := page.Items[len(page.Items)-1]
	list.NextCursor = &NotificationCursor{CreatedAt: lastItem.CreatedAt, ID: lastItem.ID}
	return list
}

type CreateNotificationDto struct {
	Type     string              `json:"type"`
	Title    string              `json:"title"`
	Message  string              `json:"message"`
	Metadata any                 `json:"metadata,omitempty"`
	GroupKey string              `json:"group_key,omitempty"`
	Target   *NotificationTarget `json:"-"`

	OncePerGroupKey bool `json:"-"`
}

type UnreadCountDto struct {
	UnreadCount int `json:"unread_count"`
}

func toDto(model NotificationModel) NotificationDto {
	dto := NotificationDto{
		ID:         model.ID,
		Type:       model.Type,
		Title:      model.Title,
		Message:    model.Message,
		IsRead:     model.IsRead,
		CreatedAt:  model.CreatedAt,
		GroupCount: model.GroupCount,
		IsGrouped:  model.IsGrouped,
	}

	if model.TargetType.Valid && model.TargetID.Valid {
		dto.TargetType = &model.TargetType.String
		dto.TargetID = &model.TargetID.String
	}

	if model.GroupKey.Valid {
		dto.GroupKey = model.GroupKey.String
	}

	if model.Metadata.Valid && model.Metadata.String != "" {
		var meta any
		if err := json.Unmarshal([]byte(model.Metadata.String), &meta); err == nil {
			dto.Metadata = meta
		}
	}

	return dto
}
