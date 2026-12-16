package vault

import (
	"encoding/base32"
	"testing"
	"time"
)

func TestMatchTotpStepAgainstRfc6238Vectors(t *testing.T) {
	secret := base32.StdEncoding.EncodeToString([]byte("12345678901234567890"))
	vectors := []struct {
		unixTime int64
		code     string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
	}

	for _, vector := range vectors {
		step, isMatch := matchTotpStep(secret, vector.code, time.Unix(vector.unixTime, 0))
		if !isMatch || step != vector.unixTime/30 {
			t.Fatalf("t=%d code=%s: expected step %d, got %d (match=%v)", vector.unixTime, vector.code, vector.unixTime/30, step, isMatch)
		}
	}
}

func TestMatchTotpStepToleratesOneStepEachSideOnly(t *testing.T) {
	secret := base32.StdEncoding.EncodeToString([]byte("12345678901234567890"))
	codeAtStepOf59 := "081804"
	moment := time.Unix(1111111109, 0)

	for _, scenario := range []struct {
		name    string
		offset  time.Duration
		isMatch bool
	}{
		{"previous step", 30 * time.Second, true},
		{"next step", -30 * time.Second, true},
		{"two steps late", 60 * time.Second, false},
		{"two steps early", -60 * time.Second, false},
	} {
		_, isMatch := matchTotpStep(secret, codeAtStepOf59, moment.Add(scenario.offset))
		if isMatch != scenario.isMatch {
			t.Fatalf("%s: expected match=%v, got %v", scenario.name, scenario.isMatch, isMatch)
		}
	}
}

func TestMatchTotpStepRejectsWrongCode(t *testing.T) {
	secret := base32.StdEncoding.EncodeToString([]byte("12345678901234567890"))
	if _, isMatch := matchTotpStep(secret, "000000", time.Unix(59, 0)); isMatch {
		t.Fatal("wrong code must not match")
	}
}
