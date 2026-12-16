package vault

import (
	"database/sql"
	"strings"
	"testing"
)

func vaultTablesAsText(t *testing.T, repository *Repository) string {
	t.Helper()
	var captured strings.Builder
	for _, query := range []string{
		`SELECT v::text FROM vault_item v`,
		`SELECT c::text FROM vault_config c`,
		`SELECT r::text FROM vault_recovery_code r`,
	} {
		queryErr := repository.DbContext.QueryTx(func(tx *sql.Tx) error {
			rows, err := tx.Query(query)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var rowText string
				if scanErr := rows.Scan(&rowText); scanErr != nil {
					return scanErr
				}
				captured.WriteString(rowText + "\n")
			}
			return rows.Err()
		})
		if queryErr != nil {
			t.Fatal(queryErr)
		}
	}
	return captured.String()
}

func TestDatabaseColumnsNeverHoldPlaintext_Postgres(t *testing.T) {
	repository := newPostgresRepository(t)
	clock := newFakeClock()
	service := NewServiceWithClock(repository, newTestSealer(t), clock.Now)

	setup, err := service.StartSetup("")
	if err != nil {
		t.Fatal(err)
	}
	confirmation, err := service.ConfirmSetup("", authenticatorCode(t, setup.Secret, clock.Now()), testSourceIP)
	if err != nil {
		t.Fatal(err)
	}
	created, err := service.CreateItem(ItemRequest{
		Title: "Titulo-Confidencial-7391", Username: "usuario-confidencial-7391", Password: textPointer("senha-confidencial-7391"),
		URL: "https://endereco-confidencial-7391.example.com", Notes: "notas-confidenciais-7391",
	})
	if err != nil {
		t.Fatal(err)
	}

	storedText := vaultTablesAsText(t, repository)

	forbidden := []string{
		"Titulo-Confidencial-7391", "usuario-confidencial-7391", "senha-confidencial-7391",
		"endereco-confidencial-7391", "notas-confidenciais-7391", setup.Secret,
	}
	forbidden = append(forbidden, confirmation.RecoveryCodes...)
	for _, secret := range forbidden {
		if strings.Contains(storedText, secret) {
			t.Fatalf("the database holds %q in clear", secret)
		}
	}
	if !strings.Contains(storedText, "\n") || strings.Count(storedText, "\n") < 12 {
		t.Fatalf("the check would be vacuous, scanned rows: %q", storedText)
	}

	revealed, err := service.RevealPassword(created.ID)
	if err != nil || revealed.Password != "senha-confidencial-7391" {
		t.Fatalf("the stored blob must decrypt back to the password: %+v (%v)", revealed, err)
	}
}
