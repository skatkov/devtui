package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func TestBase64CLI(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		input  string
		want   string
		hasErr bool
	}{
		{"encode arg", []string{"base64", "hello world"}, "", "aGVsbG8gd29ybGQ=", false},
		{"decode arg", []string{"base64", "aGVsbG8gd29ybGQ=", "--decode"}, "", "hello world", false},
		{"decode short flag", []string{"base64", "aGVsbG8gd29ybGQ=", "-d"}, "", "hello world", false},
		{"encode stdin", []string{"base64"}, "hello world", "aGVsbG8gd29ybGQ=", false},
		{"decode stdin", []string{"base64", "--decode"}, "aGVsbG8gd29ybGQ=", "hello world", false},
		{"invalid decode", []string{"base64", "invalid_base64!", "--decode"}, "", "", true},
		{"empty stdin", []string{"base64"}, "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, err := runDevtui(strings.NewReader(tt.input), tt.args...)
			if (err != nil) != tt.hasErr {
				t.Fatalf("err = %v, wantErr %v (stderr: %s)", err, tt.hasErr, stderr.String())
			}
			if !tt.hasErr && stdout.String() != tt.want {
				t.Fatalf("got %q, want %q", stdout.String(), tt.want)
			}
		})
	}
}

func TestBase64CLIFiles(t *testing.T) {
	for _, pair := range []struct{ text, b64 string }{
		{"sample.txt", "sample.base64"},
		{"json.txt", "json.base64"},
		{"binary.txt", "binary.base64"},
	} {
		t.Run(pair.text, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("../testdata", pair.text))
			if err != nil {
				t.Fatal(err)
			}
			wantB64, err := os.ReadFile(filepath.Join("../testdata", pair.b64))
			if err != nil {
				t.Fatal(err)
			}

			enc, _, err := runDevtui(bytes.NewReader(raw), "base64")
			if err != nil {
				t.Fatalf("encode %s: %v", pair.text, err)
			}
			if enc.String() != string(wantB64) {
				t.Fatalf("encode %s mismatch", pair.text)
			}

			dec, _, err := runDevtui(strings.NewReader(enc.String()), "base64", "--decode")
			if err != nil {
				t.Fatalf("decode %s: %v", pair.b64, err)
			}
			if dec.String() != string(raw) {
				t.Fatalf("round-trip %s mismatch", pair.text)
			}
		})
	}

	invalid, err := os.ReadFile(filepath.Join("../testdata", "invalid.base64"))
	if err != nil {
		t.Fatal(err)
	}
	_, stderr, err := runDevtui(bytes.NewReader(invalid), "base64", "--decode")
	if err == nil || stderr.Len() == 0 {
		t.Fatalf("expected error and stderr for invalid.base64, got err=%v stderr=%q", err, stderr.String())
	}
}

// runDevtui runs devtui in process with the given stdin, resetting the flags a
// previous run set.
func runDevtui(stdin io.Reader, args ...string) (*bytes.Buffer, *bytes.Buffer, error) {
	cmd := GetRootCmd()
	for _, sub := range cmd.Commands() {
		sub.Flags().VisitAll(func(flag *pflag.Flag) {
			_ = flag.Value.Set(flag.DefValue)
			flag.Changed = false
		})
	}

	var stdout, stderr bytes.Buffer
	cmd.SetIn(stdin)
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(args)

	err := cmd.Execute()
	return &stdout, &stderr, err
}
