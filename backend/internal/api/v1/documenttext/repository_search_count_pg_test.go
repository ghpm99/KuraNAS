package documenttext

import (
	"testing"
	"time"
)

func TestCountSearchDocumentsEqualsSearchResultsAcrossAllPages_Postgres(t *testing.T) {
	repository, service, dbContext := newDocumentTextPostgres(t)
	now := time.Now().UTC().Truncate(time.Second)
	folderID := seedLibraryEntry(t, dbContext, libraryEntry{name: "projetos", directory: "/docs", updatedAt: now, isFolder: true})
	nameMatch := seedLibraryEntry(t, dbContext, libraryEntry{name: "contrato-aluguel.pdf", directory: "/docs/projetos", size: 10, updatedAt: now, starred: true})
	contentMatch := seedLibraryEntry(t, dbContext, libraryEntry{name: "anotacoes.pdf", directory: "/docs/projetos", size: 10, updatedAt: now})
	secondContentMatch := seedLibraryEntry(t, dbContext, libraryEntry{name: "resumo.txt", directory: "/docs/projetos", size: 10, updatedAt: now})
	outsideFolder := seedLibraryEntry(t, dbContext, libraryEntry{name: "contrato-venda.pdf", directory: "/docs/outros", size: 10, updatedAt: now})
	nonMatch := seedLibraryEntry(t, dbContext, libraryEntry{name: "receita.pdf", directory: "/docs/projetos", size: 10, updatedAt: now})
	deleted := seedLibraryEntry(t, dbContext, libraryEntry{name: "contrato-antigo.pdf", directory: "/docs/projetos", size: 10, updatedAt: now})
	storeText(t, repository, nameMatch, "texto qualquer", now, "")
	storeText(t, repository, contentMatch, "clausula do contrato de aluguel", now, "")
	storeText(t, repository, secondContentMatch, "o contrato foi assinado", now, "")
	storeText(t, repository, outsideFolder, "contrato", now, "")
	storeText(t, repository, nonMatch, "bolo de chocolate", now, "")
	storeText(t, repository, deleted, "contrato", now, "")
	softDeleteFile(t, dbContext, deleted)

	scenarios := map[string]struct {
		params   DocumentSearchParams
		expected int
	}{
		"no filter":   {DocumentSearchParams{}, 4},
		"folder":      {DocumentSearchParams{FolderID: folderID}, 3},
		"format":      {DocumentSearchParams{Filter: DocumentFilter{Format: GroupPDF}}, 3},
		"favorites":   {DocumentSearchParams{Filter: DocumentFilter{FavoritesOnly: true}}, 1},
		"folder+type": {DocumentSearchParams{FolderID: folderID, Filter: DocumentFilter{Format: GroupText}}, 1},
	}
	for name, scenario := range scenarios {
		params := scenario.params
		params.Query = "contrato"
		count, err := service.CountSearchDocuments(DocumentSearchCountParams{Query: params.Query, Filter: params.Filter, FolderID: params.FolderID})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		listed := 0
		for page := 1; ; page++ {
			params.Page, params.PageSize = page, 2
			response, searchErr := service.SearchDocuments(params)
			if searchErr != nil {
				t.Fatalf("%s: %v", name, searchErr)
			}
			listed += len(response.Items)
			if !response.Pagination.HasNext {
				break
			}
		}
		if count.Total != listed || count.Total != scenario.expected {
			t.Fatalf("%s: count %d, listed %d, expected %d", name, count.Total, listed, scenario.expected)
		}
	}
}
