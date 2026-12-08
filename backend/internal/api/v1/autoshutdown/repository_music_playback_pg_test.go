package autoshutdown

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func TestHasActiveMusicPlaybackReflectsSyncedState_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_autoshutdown_it"))
	clearPlayerStates(t, repository)
	t.Cleanup(func() { clearPlayerStates(t, repository) })

	cases := []struct {
		name           string
		isPlaying      bool
		updatedAge     string
		expectedActive bool
	}{
		{"playing and fresh", true, "0 minutes", true},
		{"not playing", false, "0 minutes", false},
		{"stale", true, "10 minutes", false},
	}
	for _, testCase := range cases {
		clearPlayerStates(t, repository)
		err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(
				`INSERT INTO player_state (client_id, is_playing, updated_at)
				 VALUES ('autoshutdown-it', $1, NOW() - $2::interval)`,
				testCase.isPlaying, testCase.updatedAge)
			return execErr
		})
		if err != nil {
			t.Fatalf("%s: %v", testCase.name, err)
		}

		_, isActive, err := NewMusicPlaybackActivity(repository).ActiveReasonKey(time.Now())
		if err != nil || isActive != testCase.expectedActive {
			t.Fatalf("%s: expected %v, got %v %v", testCase.name, testCase.expectedActive, isActive, err)
		}
	}
}

func clearPlayerStates(t *testing.T, repository *Repository) {
	t.Helper()
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`DELETE FROM player_state`)
		return execErr
	})
	if err != nil {
		t.Fatal(err)
	}
}
