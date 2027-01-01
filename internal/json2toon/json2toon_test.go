package json2toon

import (
	"strings"
	"testing"

	"github.com/hannes-sistemica/toon"
)

func TestConvertUsesTwoSpaceIndent(t *testing.T) {
	t.Parallel()

	got, err := Convert(`{"user":{"id":1}}`)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if got != "user:\n  id: 1" {
		t.Errorf("expected two-space indent, got %q", got)
	}
}

func TestConvertWithOptionsErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{"syntax error", `{"a" 1}`, "JSON syntax error at offset"},
		{"empty input", ``, "JSON parsing error: EOF"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := ConvertWithOptions(tt.input, toon.EncodeOptions{})
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("ConvertWithOptions(%q) error = %v, want %q", tt.input, err, tt.wantErr)
			}
		})
	}
}
