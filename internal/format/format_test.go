package format

import (
	"strings"
	"testing"
)

func TestJSON(t *testing.T) {
	t.Parallel()

	if got := JSON(`{"a":1,"b":[2,3]}`); got != "{\n  \"a\": 1,\n  \"b\": [\n    2,\n    3\n  ]\n}\n" {
		t.Fatalf("JSON() = %q", got)
	}
	if got := JSON("{bad"); got != "{bad" {
		t.Fatalf("invalid JSON() = %q, want unchanged", got)
	}
}

func TestRepairJSON(t *testing.T) {
	t.Parallel()

	got, err := RepairJSON("{'a': 1,}")
	if err != nil {
		t.Fatalf("RepairJSON() error = %v", err)
	}
	if got != `{"a":1}` {
		t.Fatalf("RepairJSON() = %q, want %q", got, `{"a":1}`)
	}
}

func TestTOML(t *testing.T) {
	t.Parallel()

	got, err := TOML("a=1\n[s]\nb='x'")
	if err != nil {
		t.Fatalf("TOML() error = %v", err)
	}
	if !strings.Contains(got, "a = 1") || !strings.Contains(got, "b = 'x'") {
		t.Fatalf("TOML() = %q", got)
	}
	if _, err := TOML("a ="); err == nil {
		t.Fatal("expected error for invalid TOML")
	}
}

func TestCSS(t *testing.T) {
	t.Parallel()

	got, err := CSS("a{color:red;margin:0}")
	if err != nil {
		t.Fatalf("CSS() error = %v", err)
	}
	if want := "a {\n  color: red;\n  margin: 0;\n}\n"; got != want {
		t.Fatalf("CSS() = %q, want %q", got, want)
	}
	minGot, err := MinifyCSS("a { color: red; margin: 0; }\nb { x: y; }")
	if err != nil {
		t.Fatalf("MinifyCSS() error = %v", err)
	}
	if want := "a{color:red;margin:0}b{x:y}"; minGot != want {
		t.Fatalf("MinifyCSS() = %q, want %q", minGot, want)
	}
}

func TestGraphQL(t *testing.T) {
	t.Parallel()

	got, err := GraphQL("{ a { b } }")
	if err != nil {
		t.Fatalf("GraphQL() error = %v", err)
	}
	if want := "query {\n\ta {\n\t\tb\n\t}\n}\n"; got != want {
		t.Fatalf("GraphQL() = %q, want %q", got, want)
	}
	if _, err := GraphQL("query {"); err == nil {
		t.Fatal("expected error for invalid GraphQL")
	}
}

func TestHTML(t *testing.T) {
	t.Parallel()

	if got := HTML("<div><p>hi</p></div>"); got != "<div>\n  <p>\n    hi\n  </p>\n</div>" {
		t.Fatalf("HTML() = %q", got)
	}
}

func TestMarkdown(t *testing.T) {
	t.Parallel()

	if got := Markdown(""); got != "" {
		t.Fatalf("Markdown(\"\") = %q, want empty", got)
	}
	got := Markdown("# Hello")
	if !strings.Contains(got, "Hello") || got == "# Hello" {
		t.Fatalf("Markdown(# Hello) = %q, want rendered output", got)
	}
}
