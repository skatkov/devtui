package cmd

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/skatkov/devtui/internal/ui"
)

func TestTransformCommands(t *testing.T) {
	tests := []struct {
		cmd        string
		input      string
		want       string
		invalid    string
		emptyError bool
	}{
		{"cssmin", "a { color: red; margin: 0; }\nb { x: y; }", "a{color:red;margin:0}b{x:y}", "", false},
		{"csv2json", "name,age\nAlice,30", `"name": "Alice"`, "\"a", true},
		{"htmlfmt", "<div><p>hi</p></div>", "<div>\n  <p>\n    hi\n  </p>\n</div>", "", true},
		{"json2toml", `{"name":"myapp","port":8080}`, "port = 8080", "{bad", true},
		{"json2xml", `{"item":"value"}`, "<item>value</item>", "{bad", true},
		{"json2yaml", `{"name":"myapp"}`, "name: myapp", "{bad", true},
		{"jsonfmt", `{"a":1}`, "{\n  \"a\": 1\n}\n", "", false},
		{"jsonrepair", "{'name':'Alice',}", `{"name":"Alice"}`, "", true},
		{"jsonstruct", `{"name":"Alice"}`, "type Root struct", "{bad", true},
		{"toml2json", "name = 'myapp'\nport = 8080", `"port": 8080`, "a =", false},
		{"toml2yaml", "name = 'myapp'", "name: myapp", "a =", true},
		{"tomlfmt", "a=1", "a = 1", "a =", false},
		{"xml2json", "<root><item>value</item></root>", `"item": "value"`, "<root>", true},
		{"yaml2json", "name: Alice\nage: 30", `"name": "Alice"`, "a: [", true},
		{"yaml2toml", "name: myapp\nversion: 1.0.0", "name = 'myapp'", "a: [", true},
		{"yamlfmt", "name:   Alice", "name: Alice", "{bad", true},
		{"yamlstruct", "name: Alice", "type Root struct", "a: [", true},
	}

	for _, tt := range tests {
		t.Run(tt.cmd+"/stdin", func(t *testing.T) {
			stdout, _, err := runDevtui(strings.NewReader(tt.input), tt.cmd)
			if err != nil {
				t.Fatalf("%s stdin error = %v", tt.cmd, err)
			}
			if !strings.Contains(stdout.String(), tt.want) {
				t.Fatalf("%s output = %q, want substring %q", tt.cmd, stdout.String(), tt.want)
			}
		})

		t.Run(tt.cmd+"/arg", func(t *testing.T) {
			stdout, _, err := runDevtui(strings.NewReader(""), tt.cmd, tt.input)
			if err != nil {
				t.Fatalf("%s arg error = %v", tt.cmd, err)
			}
			if !strings.Contains(stdout.String(), tt.want) {
				t.Fatalf("%s arg output = %q, want substring %q", tt.cmd, stdout.String(), tt.want)
			}
		})

		if tt.emptyError {
			t.Run(tt.cmd+"/empty", func(t *testing.T) {
				_, _, err := runDevtui(strings.NewReader(""), tt.cmd)
				if err == nil || !strings.Contains(strings.ToLower(err.Error()), "no input provided") {
					t.Fatalf("%s empty error = %v, want no input provided", tt.cmd, err)
				}
			})
		} else {
			t.Run(tt.cmd+"/empty_ok", func(t *testing.T) {
				if _, _, err := runDevtui(strings.NewReader(""), tt.cmd); err != nil {
					t.Fatalf("%s empty input error = %v", tt.cmd, err)
				}
			})
		}

		if tt.invalid != "" {
			t.Run(tt.cmd+"/invalid", func(t *testing.T) {
				_, _, err := runDevtui(strings.NewReader(tt.invalid), tt.cmd)
				if err == nil {
					t.Fatalf("%s expected error for %q", tt.cmd, tt.invalid)
				}
			})
		}
	}
}

func TestTransformCommandExactOutput(t *testing.T) {
	tests := []struct {
		name  string
		cmd   string
		input string
		want  string
	}{
		{"cssmin no trailing newline", "cssmin", "a { b: c; }", "a{b:c}"},
		{"jsonfmt single newline", "jsonfmt", "{\"a\":1}\r\n\n \t", "{\n  \"a\": 1\n}\n"},
		{"jsonfmt invalid unchanged", "jsonfmt", `{"a":`, `{"a":`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, _, err := runDevtui(strings.NewReader(tt.input), tt.cmd)
			if err != nil {
				t.Fatalf("%s error = %v", tt.cmd, err)
			}
			if stdout.String() != tt.want {
				t.Fatalf("%s output = %q, want %q", tt.cmd, stdout.String(), tt.want)
			}
		})
	}
}

func TestTransformCommandReadErrorAndFileHint(t *testing.T) {
	readErr := errors.New("boom")
	_, _, err := runDevtui(iotest.ErrReader(readErr), "yaml2json")
	if !errors.Is(err, readErr) {
		t.Fatalf("expected %v, got %v", readErr, err)
	}

	if _, _, err := runDevtui(strings.NewReader(""), "json2toml", "config.json"); err == nil || !strings.Contains(err.Error(), "looks like a file path") {
		t.Fatalf("expected file path hint, got %v", err)
	}

	tuiCmd, _, _ := GetRootCmd().Find([]string{"json2toml"})
	if !strings.Contains(tuiCmd.Long, "Convert JSON to TOML") || !strings.Contains(tuiCmd.Long, "--tui") {
		t.Fatalf("unexpected json2toml Long: %q", tuiCmd.Long)
	}
	if !strings.Contains(tuiCmd.Example, "from stdin") || !strings.Contains(tuiCmd.Example, "--tui") {
		t.Fatalf("unexpected json2toml Example: %q", tuiCmd.Example)
	}
	plainCmd, _, _ := GetRootCmd().Find([]string{"json2yaml"})
	if strings.Contains(plainCmd.Long, "--tui") || strings.Contains(plainCmd.Example, "--tui") {
		t.Fatalf("unexpected --tui docs on json2yaml: long=%q example=%q", plainCmd.Long, plainCmd.Example)
	}
}

func TestTransformCommandsTUI(t *testing.T) {
	tests := []struct {
		cmd     string
		input   string
		invalid string
		want    string
	}{
		{"json2toml", `{"a": "b"}`, "{bad", "a = 'b'\n"},
		{"toml2json", "a = 1", "a =", "{\n  \"a\": 1\n}\n"},
		{"tomlfmt", "a=1", "a =", "a = 1\n"},
	}

	for _, tt := range tests {
		t.Run(tt.cmd+"/ok", func(t *testing.T) {
			errQuit := errors.New("quit")
			started := captureProgram(t, errQuit)

			_, _, err := runDevtui(strings.NewReader(tt.input), tt.cmd, "--tui")
			if !errors.Is(err, errQuit) {
				t.Fatalf("expected %v, got %v", errQuit, err)
			}
			model, ok := (*started).(ui.SimplePager)
			if !ok {
				t.Fatalf("expected ui.SimplePager, got %T", *started)
			}
			if model.FormattedContent != tt.want {
				t.Fatalf("FormattedContent = %q, want %q", model.FormattedContent, tt.want)
			}
		})

		t.Run(tt.cmd+"/invalid", func(t *testing.T) {
			started := captureProgram(t, nil)

			_, _, err := runDevtui(strings.NewReader(tt.invalid), tt.cmd, "--tui")
			if err == nil {
				t.Fatalf("expected error for invalid %s input", tt.cmd)
			}
			if *started != nil {
				t.Fatalf("expected no program to start, got %T", *started)
			}
		})
	}
}

func TestDelimitedCommands(t *testing.T) {
	tests := []struct {
		name  string
		cmd   string
		input string
		args  []string
		want  string
	}{
		{
			name:  "csv default",
			cmd:   "csv2md",
			input: "a,b\n1,2\n",
			want:  "| a | b | \n| --- | --- | \n| 1 | 2 | \n",
		},
		{
			name:  "csv header and align",
			cmd:   "csv2md",
			input: "name,age\nAlice,30\n",
			args:  []string{"--header", "Users", "--align"},
			want:  "# Users\n\n| name  | age | \n| ----- | --- | \n| Alice | 30  | \n",
		},
		{
			name:  "tsv default",
			cmd:   "tsv2md",
			input: "a\tb\n1\t2\n",
			want:  "| a | b | \n| --- | --- | \n| 1 | 2 | \n",
		},
		{
			name:  "tsv header and align",
			cmd:   "tsv2md",
			input: "name\tage\nAlice\t30\n",
			args:  []string{"--header", "Users", "--align"},
			want:  "# Users\n\n| name  | age | \n| ----- | --- | \n| Alice | 30  | \n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, _, err := runDevtui(strings.NewReader(tt.input), append([]string{tt.cmd}, tt.args...)...)
			if err != nil {
				t.Fatalf("%s error = %v", tt.cmd, err)
			}
			if stdout.String() != tt.want {
				t.Fatalf("%s output = %q, want %q", tt.cmd, stdout.String(), tt.want)
			}
		})
	}

	if stdout, _, err := runDevtui(nil, "csv2md", "a,b\n1,2\n"); err != nil || stdout.String() != "| a | b | \n| --- | --- | \n| 1 | 2 | \n" {
		t.Fatalf("csv2md arg = %q, err = %v", stdout.String(), err)
	}

	readErr := errors.New("read failed")
	if _, _, err := runDevtui(iotest.ErrReader(readErr), "csv2md"); !errors.Is(err, readErr) {
		t.Fatalf("expected %v, got %v", readErr, err)
	}
	if _, _, err := runDevtui(strings.NewReader("\"unclosed"), "tsv2md"); err == nil {
		t.Fatal("expected parse error for invalid TSV")
	}

	sub, _, _ := GetRootCmd().Find([]string{"csv2md"})
	failOutput(t, sub)
	cmd := GetRootCmd()
	cmd.SetIn(strings.NewReader("a,b\n1,2\n"))
	cmd.SetArgs([]string{"csv2md"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected write error")
	}
}
