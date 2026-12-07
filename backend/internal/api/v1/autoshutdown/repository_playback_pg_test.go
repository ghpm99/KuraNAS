package autoshutdown

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func TestHasActiveVideoPlaybackReflectsSyncedState_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_autoshutdown_it"))
	clearPlaybackStates(t, repository)
	t.Cleanup(func() { clearPlaybackStates(t, repository) })

	cases := []struct {
		name           string
		isPaused       bool
		isCompleted    bool
		lastUpdateAge  string
		expectedActive bool
	}{
		{"playing and fresh", false, false, "0 minutes", true},
		{"paused", true, false, "0 minutes", false},
		{"completed", false, true, "0 minutes", false},
		{"stale", false, false, "10 minutes", false},
	}
	for _, testCase := range cases {
		clearPlaybackStates(t, repository)
		err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(
				`INSERT INTO video_playback_state (client_id, is_paused, completed, last_update)
				 VALUES ('autoshutdown-it', $1, $2, NOW() - $3::interval)`,
				testCase.isPaused, testCase.isCompleted, testCase.lastUpdateAge)
			return execErr
		})
		if err != nil {
			t.Fatalf("%s: %v", testCase.name, err)
		}

		_, isActive, err := NewVideoPlaybackActivity(repository).ActiveReasonKey(time.Now())
		if err != nil || isActive != testCase.expectedActive {
			t.Fatalf("%s: expected %v, got %v %v", testCase.name, testCase.expectedActive, isActive, err)
		}
	}
}

func clearPlaybackStates(t *testing.T, repository *Repository) {
	t.Helper()
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`DELETE FROM video_playback_state`)
		return execErr
	})
	if err != nil {
		t.Fatal(err)
	}
}
