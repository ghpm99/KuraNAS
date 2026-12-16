package vault

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func newPostgresRepository(t *testing.T) *Repository {
	t.Helper()
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_vault_it"))
	resetVaultTables(t, repository)
	t.Cleanup(func() { resetVaultTables(t, repository) })
	return repository
}

func resetVaultTables(t *testing.T, repository *Repository) {
	t.Helper()
	err := repository.DbContext.ExecTx(func(tx *sql.Tx) error {
		statements := []string{
			`DELETE FROM vault_item`,
			`DELETE FROM vault_recovery_code`,
			`UPDATE vault_config SET totp_secret_ciphertext = NULL, pending_totp_secret_ciphertext = NULL, pending_created_at = NULL, confirmed_at = NULL, last_used_step = 0`,
		}
		for _, statement := range statements {
			if _, err := tx.Exec(statement); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("reset vault tables: %v", err)
	}
}

func TestConfigLifecycle_Postgres(t *testing.T) {
	repository := newPostgresRepository(t)
	now := time.Now().UTC().Truncate(time.Second)

	initial, err := repository.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	if initial.IsConfigured() || initial.PendingTotpSecretCiphertext != nil {
		t.Fatalf("expected an empty configuration, got %+v", initial)
	}

	if err := repository.SavePendingSecret([]byte("pending-sealed"), now); err != nil {
		t.Fatal(err)
	}
	pending, _ := repository.GetConfig()
	if string(pending.PendingTotpSecretCiphertext) != "pending-sealed" || pending.PendingCreatedAt == nil {
		t.Fatalf("pending secret not stored: %+v", pending)
	}

	codes := []RecoveryCodeModel{{Salt: []byte("s1"), CodeHash: []byte("h1")}, {Salt: []byte("s2"), CodeHash: []byte("h2")}}
	if err := repository.ActivatePendingSecret(now, 42, codes); err != nil {
		t.Fatal(err)
	}
	active, _ := repository.GetConfig()
	if !active.IsConfigured() || active.LastUsedStep != 42 || active.PendingTotpSecretCiphertext != nil {
		t.Fatalf("activation did not promote the pending secret: %+v", active)
	}
	if err := repository.ActivatePendingSecret(now, 43, codes); err == nil {
		t.Fatal("activating without a pending secret must fail")
	}
}

func TestLastUsedStepOnlyAdvances_Postgres(t *testing.T) {
	repository := newPostgresRepository(t)

	for _, scenario := range []struct {
		step     int64
		expected bool
	}{{10, true}, {10, false}, {9, false}, {11, true}} {
		isAdvanced, err := repository.AdvanceLastUsedStep(scenario.step)
		if err != nil {
			t.Fatal(err)
		}
		if isAdvanced != scenario.expected {
			t.Fatalf("step %d: expected advanced=%v, got %v", scenario.step, scenario.expected, isAdvanced)
		}
	}
}

func TestRecoveryCodesSingleUseAndReplace_Postgres(t *testing.T) {
	repository := newPostgresRepository(t)
	codes := []RecoveryCodeModel{{Salt: []byte("s1"), CodeHash: []byte("h1")}, {Salt: []byte("s2"), CodeHash: []byte("h2")}}
	if err := repository.ReplaceRecoveryCodes(codes); err != nil {
		t.Fatal(err)
	}

	unused, err := repository.ListUnusedRecoveryCodes()
	if err != nil || len(unused) != 2 {
		t.Fatalf("expected 2 unused codes, got %d (%v)", len(unused), err)
	}

	firstMark, _ := repository.MarkRecoveryCodeUsed(unused[0].ID, time.Now())
	secondMark, _ := repository.MarkRecoveryCodeUsed(unused[0].ID, time.Now())
	if !firstMark || secondMark {
		t.Fatalf("a recovery code must be consumable once: first=%v second=%v", firstMark, secondMark)
	}

	if err := repository.ReplaceRecoveryCodes(codes[:1]); err != nil {
		t.Fatal(err)
	}
	replaced, _ := repository.ListUnusedRecoveryCodes()
	if len(replaced) != 1 {
		t.Fatalf("expected the old set to be gone, got %d codes", len(replaced))
	}
}

func TestItemCrud_Postgres(t *testing.T) {
	repository := newPostgresRepository(t)
	createdAt := time.Now().UTC().Truncate(time.Second)

	created, err := repository.InsertItem([]byte("blob-1"), createdAt)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := repository.UpdateItem(created.ID, []byte("blob-2"), createdAt.Add(time.Minute))
	if err != nil || string(updated.ContentCiphertext) != "blob-2" || !updated.CreatedAt.Equal(createdAt) {
		t.Fatalf("update failed: %+v (%v)", updated, err)
	}
	listed, _ := repository.ListItems()
	if len(listed) != 1 {
		t.Fatalf("expected 1 item, got %d", len(listed))
	}
	loaded, err := repository.GetItem(created.ID)
	if err != nil || string(loaded.ContentCiphertext) != "blob-2" {
		t.Fatalf("get failed: %+v (%v)", loaded, err)
	}

	isDeleted, _ := repository.DeleteItem(created.ID)
	isDeletedAgain, _ := repository.DeleteItem(created.ID)
	if !isDeleted || isDeletedAgain {
		t.Fatalf("delete flags wrong: %v %v", isDeleted, isDeletedAgain)
	}
	if _, err := repository.GetItem(created.ID); err == nil {
		t.Fatal("expected not found after delete")
	}
}
