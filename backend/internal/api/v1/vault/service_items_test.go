package vault

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func textPointer(text string) *string { return &text }

func TestCreatedItemIsStoredAsOneEncryptedBlobWithNoPlaintext(t *testing.T) {
	service, repository, _ := newTestService(t)

	created, err := service.CreateItem(ItemRequest{
		Title: "Banco Itaú", Username: "dono@example.com", Password: textPointer("s3nha-super-secreta"),
		URL: "https://banco.example.com", Notes: "conta pessoal",
	})
	if err != nil {
		t.Fatal(err)
	}

	stored, _ := repository.GetItem(created.ID)
	for _, plaintext := range []string{"Banco", "dono@example.com", "s3nha-super-secreta", "banco.example.com", "conta pessoal"} {
		if strings.Contains(string(stored.ContentCiphertext), plaintext) {
			t.Fatalf("stored blob leaks %q", plaintext)
		}
	}
}

func TestEachItemBlobUsesItsOwnNonce(t *testing.T) {
	service, repository, _ := newTestService(t)
	request := ItemRequest{Title: "Igual", Password: textPointer("mesma")}

	first, _ := service.CreateItem(request)
	second, _ := service.CreateItem(request)

	firstModel, _ := repository.GetItem(first.ID)
	secondModel, _ := repository.GetItem(second.ID)
	if string(firstModel.ContentCiphertext[:12]) == string(secondModel.ContentCiphertext[:12]) {
		t.Fatal("two blobs must not share a nonce")
	}
}

func TestItemsNeverCarryThePasswordExceptWhenRevealed(t *testing.T) {
	service, _, _ := newTestService(t)
	created, _ := service.CreateItem(ItemRequest{Title: "Site", Password: textPointer("segredo-do-site")})

	detail, _ := service.GetItem(created.ID)
	listing, _ := service.ListItems("", 1, 10)
	revealed, err := service.RevealPassword(created.ID)

	for _, rendered := range []string{fmt.Sprintf("%+v", detail), fmt.Sprintf("%+v", listing), fmt.Sprintf("%+v", created)} {
		if strings.Contains(rendered, "segredo-do-site") {
			t.Fatalf("password leaked in %s", rendered)
		}
	}
	if err != nil || revealed.Password != "segredo-do-site" {
		t.Fatalf("expected the password on reveal, got %+v (%v)", revealed, err)
	}
}

func TestCreateItemRequiresATitle(t *testing.T) {
	service, _, _ := newTestService(t)

	if _, err := service.CreateItem(ItemRequest{Title: "   "}); !errors.Is(err, ErrItemTitleRequired) {
		t.Fatalf("expected ErrItemTitleRequired, got %v", err)
	}
}

func TestUpdateWithoutPasswordKeepsTheCurrentOneAndWithPasswordReplacesIt(t *testing.T) {
	service, _, clock := newTestService(t)
	created, _ := service.CreateItem(ItemRequest{Title: "Antes", Password: textPointer("original")})
	clock.Advance(time.Hour)

	updated, err := service.UpdateItem(created.ID, ItemRequest{Title: "Depois", Username: "novo"})
	if err != nil {
		t.Fatal(err)
	}
	keptPassword, _ := service.RevealPassword(created.ID)
	service.UpdateItem(created.ID, ItemRequest{Title: "Depois", Password: textPointer("trocada")})
	replacedPassword, _ := service.RevealPassword(created.ID)
	emptiedPassword, _ := service.UpdateItem(created.ID, ItemRequest{Title: "Depois", Password: textPointer("")})
	revealedEmpty, _ := service.RevealPassword(emptiedPassword.ID)

	if updated.Title != "Depois" || updated.Username != "novo" || !updated.UpdatedAt.After(updated.CreatedAt) {
		t.Fatalf("unexpected update result: %+v", updated)
	}
	if keptPassword.Password != "original" || replacedPassword.Password != "trocada" || revealedEmpty.Password != "" {
		t.Fatalf("password handling wrong: %q %q %q", keptPassword.Password, replacedPassword.Password, revealedEmpty.Password)
	}
}

func TestMissingItemsAnswerNotFound(t *testing.T) {
	service, _, _ := newTestService(t)

	_, getErr := service.GetItem(99)
	_, revealErr := service.RevealPassword(99)
	_, updateErr := service.UpdateItem(99, ItemRequest{Title: "x"})
	deleteErr := service.DeleteItem(99)

	for name, err := range map[string]error{"get": getErr, "reveal": revealErr, "update": updateErr, "delete": deleteErr} {
		if !errors.Is(err, ErrItemNotFound) {
			t.Fatalf("%s: expected ErrItemNotFound, got %v", name, err)
		}
	}
}

func TestDeleteRemovesTheItemForGood(t *testing.T) {
	service, _, _ := newTestService(t)
	created, _ := service.CreateItem(ItemRequest{Title: "Apagar"})

	if err := service.DeleteItem(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetItem(created.ID); !errors.Is(err, ErrItemNotFound) {
		t.Fatalf("expected the item to be gone, got %v", err)
	}
}

func TestSearchMatchesTitleUsernameAndUrlIgnoringCaseAndAccents(t *testing.T) {
	service, _, _ := newTestService(t)
	service.CreateItem(ItemRequest{Title: "Cartão de Crédito", Username: "ninguém"})
	service.CreateItem(ItemRequest{Title: "Outro", Username: "JOÃO"})
	service.CreateItem(ItemRequest{Title: "Terceiro", URL: "https://Café.example.com"})
	service.CreateItem(ItemRequest{Title: "Sem relação", Notes: "cartao aparece só nas notas", Password: textPointer("cartao")})

	scenarios := []struct {
		query         string
		expectedCount int
	}{
		{"CARTAO", 1},
		{"credito", 1},
		{"joao", 1},
		{"NINGUEM", 1},
		{"cafe", 1},
		{"", 4},
		{"inexistente", 0},
	}
	for _, scenario := range scenarios {
		listing, err := service.ListItems(scenario.query, 1, 50)
		if err != nil || len(listing.Items) != scenario.expectedCount {
			t.Fatalf("query %q: expected %d items, got %d (%v)", scenario.query, scenario.expectedCount, len(listing.Items), err)
		}
	}
}

func TestListItemsPaginates(t *testing.T) {
	service, _, _ := newTestService(t)
	for index := 1; index <= 5; index++ {
		service.CreateItem(ItemRequest{Title: fmt.Sprintf("Item %d", index)})
	}

	firstPage, _ := service.ListItems("", 1, 2)
	lastPage, _ := service.ListItems("", 3, 2)
	beyondLast, _ := service.ListItems("", 9, 2)

	if len(firstPage.Items) != 2 || !firstPage.Pagination.HasNext || firstPage.Pagination.HasPrev {
		t.Fatalf("unexpected first page: %+v", firstPage.Pagination)
	}
	if len(lastPage.Items) != 1 || lastPage.Pagination.HasNext || !lastPage.Pagination.HasPrev {
		t.Fatalf("unexpected last page: %+v", lastPage.Pagination)
	}
	if beyondLast.Items == nil || len(beyondLast.Items) != 0 {
		t.Fatalf("a page past the end must be an empty list, got %v", beyondLast.Items)
	}
}
