package vault

import (
	"database/sql"
	"errors"
	"strings"

	"nas-go/api/pkg/utils"
)

func (s *Service) ListItems(query string, page int, pageSize int) (utils.PaginationResponse[ItemDto], error) {
	models, err := s.repository.ListItems()
	if err != nil {
		return utils.PaginationResponse[ItemDto]{}, err
	}

	foldedQuery := foldForSearch(strings.TrimSpace(query))
	var matchingItems []ItemDto
	for _, model := range models {
		content, openErr := openItemContent(s.sealer, model.ContentCiphertext)
		if openErr != nil {
			return utils.PaginationResponse[ItemDto]{}, openErr
		}
		if doesItemMatchQuery(content, foldedQuery) {
			matchingItems = append(matchingItems, toItemDto(model, content))
		}
	}

	return paginateItems(matchingItems, page, pageSize), nil
}

func paginateItems(items []ItemDto, page int, pageSize int) utils.PaginationResponse[ItemDto] {
	start := min((page-1)*pageSize, len(items))
	end := min(start+pageSize, len(items))

	pageItems := items[start:end]
	if pageItems == nil {
		pageItems = []ItemDto{}
	}
	return utils.PaginationResponse[ItemDto]{
		Items: pageItems,
		Pagination: utils.Pagination{
			Page:     page,
			PageSize: pageSize,
			HasNext:  end < len(items),
			HasPrev:  page > 1,
		},
	}
}

func (s *Service) GetItem(id int) (ItemDto, error) {
	model, content, err := s.loadItem(id)
	if err != nil {
		return ItemDto{}, err
	}
	return toItemDto(model, content), nil
}

// RevealPassword returns the password of one item; it is the only path that
// ever hands a stored password back to a client.
func (s *Service) RevealPassword(id int) (ItemPasswordDto, error) {
	_, content, err := s.loadItem(id)
	if err != nil {
		return ItemPasswordDto{}, err
	}
	return ItemPasswordDto{Password: content.Password}, nil
}

func (s *Service) CreateItem(request ItemRequest) (ItemDto, error) {
	if strings.TrimSpace(request.Title) == "" {
		return ItemDto{}, ErrItemTitleRequired
	}

	content := contentFromRequest(request, "")
	sealedContent, err := sealItemContent(s.sealer, content)
	if err != nil {
		return ItemDto{}, err
	}

	model, err := s.repository.InsertItem(sealedContent, s.now())
	if err != nil {
		return ItemDto{}, err
	}
	return toItemDto(model, content), nil
}

// UpdateItem replaces the item content; an absent password keeps the current one.
func (s *Service) UpdateItem(id int, request ItemRequest) (ItemDto, error) {
	if strings.TrimSpace(request.Title) == "" {
		return ItemDto{}, ErrItemTitleRequired
	}

	_, currentContent, err := s.loadItem(id)
	if err != nil {
		return ItemDto{}, err
	}

	content := contentFromRequest(request, currentContent.Password)
	sealedContent, err := sealItemContent(s.sealer, content)
	if err != nil {
		return ItemDto{}, err
	}

	model, err := s.repository.UpdateItem(id, sealedContent, s.now())
	if errors.Is(err, sql.ErrNoRows) {
		return ItemDto{}, ErrItemNotFound
	}
	if err != nil {
		return ItemDto{}, err
	}
	return toItemDto(model, content), nil
}

func (s *Service) DeleteItem(id int) error {
	isDeleted, err := s.repository.DeleteItem(id)
	if err != nil {
		return err
	}
	if !isDeleted {
		return ErrItemNotFound
	}
	return nil
}

func contentFromRequest(request ItemRequest, currentPassword string) ItemContent {
	password := currentPassword
	if request.Password != nil {
		password = *request.Password
	}
	return ItemContent{
		Title:    strings.TrimSpace(request.Title),
		Username: request.Username,
		Password: password,
		URL:      request.URL,
		Notes:    request.Notes,
	}
}

func (s *Service) loadItem(id int) (ItemModel, ItemContent, error) {
	model, err := s.repository.GetItem(id)
	if errors.Is(err, sql.ErrNoRows) {
		return ItemModel{}, ItemContent{}, ErrItemNotFound
	}
	if err != nil {
		return ItemModel{}, ItemContent{}, err
	}

	content, err := openItemContent(s.sealer, model.ContentCiphertext)
	if err != nil {
		return ItemModel{}, ItemContent{}, err
	}
	return model, content, nil
}
