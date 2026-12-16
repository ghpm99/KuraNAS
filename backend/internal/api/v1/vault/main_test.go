package vault

import (
	"os"
	"testing"

	"nas-go/api/pkg/i18n"
)

func TestMain(m *testing.M) {
	if err := i18n.LoadTranslations(); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
