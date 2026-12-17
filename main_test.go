package main

import (
	"github.com/gemaraproj/go-gemara"
	"github.com/privateerproj/privateer-sdk/config"
	"testing"
)

func TestReview(t *testing.T) {
	for _, test := range []struct {
		input      string
		result     gemara.Result
		message    string
		confidence gemara.ConfidenceLevel
	}{
		{"0", gemara.Failed, "No approval required", gemara.High},
		{"1", gemara.Passed, "Required approvals: 1", gemara.High},
		{"2", gemara.Passed, "Required approvals: 2", gemara.High},
		{"unavailable", gemara.NeedsReview, "Review setting unavailable", gemara.Undetermined},
	} {
		t.Run(test.input, func(t *testing.T) {
			p, err := load(&config.Config{Vars: map[string]any{"approvals": test.input}})
			if err != nil {
				t.Fatal(err)
			}
			got, msg, confidence := RequireApproval(p.(Payload))
			if got != test.result || msg != test.message || confidence != test.confidence {
				t.Errorf("unexpected result %v %q %v", got, msg, confidence)
			}
		})
	}
}

func TestRejectMalformed(t *testing.T) {
	for _, input := range []any{"-1", "one", "", nil, 1} {
		if _, err := load(&config.Config{Vars: map[string]any{"approvals": input}}); err == nil {
			t.Errorf("accepted %#v", input)
		}
	}
}
