package image

import (
	"encoding/json"
	"testing"
)

func TestValidateClassificationResult(t *testing.T) {
	scenarios := []struct {
		name    string
		result  string
		wantErr bool
	}{
		{"valid", `{"category":"photo","confidence":0.9,"suggested_name":"x","caption":"a cat","tags":["cat"],"ocr_text":""}`, false},
		{"missing caption", `{"category":"photo"}`, true},
		{"invalid category", `{"category":"spaceship","confidence":0.9}`, true},
		{"not json", `photo`, true},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			err := ValidateClassificationResult(json.RawMessage(scenario.result))
			if (err != nil) != scenario.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, scenario.wantErr)
			}
		})
	}
}
