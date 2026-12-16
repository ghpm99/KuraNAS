package vault

import (
	"regexp"
	"testing"
)

func TestGeneratedRecoveryCodesFollowTheFormatAndAreUnique(t *testing.T) {
	plainCodes, models, err := generateRecoveryCodeSet()
	if err != nil {
		t.Fatal(err)
	}

	format := regexp.MustCompile(`^[a-z2-9]{4}-[a-z2-9]{4}$`)
	seen := map[string]bool{}
	for index, code := range plainCodes {
		if !format.MatchString(code) || seen[code] {
			t.Fatalf("code %q is malformed or repeated", code)
		}
		seen[code] = true
		if !isRecoveryCodeMatch(models[index], code) {
			t.Fatalf("model %d must match its own code", index)
		}
	}
}

func TestRecoveryCodeMatchingIgnoresCaseAndSpaces(t *testing.T) {
	plainCodes, models, _ := generateRecoveryCodeSet()

	if !isRecoveryCodeMatch(models[0], "  "+plainCodes[0]+" ") {
		t.Fatal("surrounding spaces must be ignored")
	}
	if isRecoveryCodeMatch(models[0], plainCodes[1]) {
		t.Fatal("a different code must not match")
	}
}
