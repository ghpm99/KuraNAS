package vault

import (
	"encoding/json"
	"fmt"
)

// ItemContent is everything a vault item holds; it is sealed as one blob.
type ItemContent struct {
	Title    string `json:"title"`
	Username string `json:"username"`
	Password string `json:"password"`
	URL      string `json:"url"`
	Notes    string `json:"notes"`
}

func sealItemContent(sealer Sealer, content ItemContent) ([]byte, error) {
	serialized, err := json.Marshal(content)
	if err != nil {
		return nil, fmt.Errorf("vault: serialize item content: %w", err)
	}
	sealed, err := sealer.Seal(serialized)
	if err != nil {
		return nil, fmt.Errorf("vault: seal item content: %w", err)
	}
	return sealed, nil
}

func openItemContent(sealer Sealer, sealed []byte) (ItemContent, error) {
	serialized, err := sealer.Open(sealed)
	if err != nil {
		return ItemContent{}, fmt.Errorf("vault: open item content: %w", err)
	}

	var content ItemContent
	if err := json.Unmarshal(serialized, &content); err != nil {
		return ItemContent{}, fmt.Errorf("vault: parse item content: %w", err)
	}
	return content, nil
}

func toItemDto(model ItemModel, content ItemContent) ItemDto {
	return ItemDto{
		ID:        model.ID,
		Title:     content.Title,
		Username:  content.Username,
		URL:       content.URL,
		Notes:     content.Notes,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}
}
