package music

import (
	"encoding/json"
	"testing"
)

func TestValidateArtistClustersResult(t *testing.T) {
	scenarios := []struct {
		name    string
		result  string
		wantErr bool
	}{
		{"valid clusters", `{"clusters":[{"name":"Rock","artists":["A","B"]}]}`, false},
		{"valid empty clusters", `{"clusters":[]}`, false},
		{"fenced json", "```json\n{\"clusters\":[{\"name\":\"Rock\",\"artists\":[]}]}\n```", false},
		{"missing clusters key", `{"other":1}`, true},
		{"not json", `rock and roll`, true},
		{"empty cluster name", `{"clusters":[{"name":" ","artists":["A"]}]}`, true},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			err := ValidateArtistClustersResult(json.RawMessage(scenario.result))
			if (err != nil) != scenario.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, scenario.wantErr)
			}
		})
	}
}
