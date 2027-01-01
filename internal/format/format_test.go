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
	tabGot, err := CSSWithOptions("a{color:red}", 4, true, false)
	if err != nil {
		t.Fatalf("CSSWithOptions() error = %v", err)
	}
	if want := "a {\n\tcolor: red\n}\n"; tabGot != want {
		t.Fatalf("CSSWithOptions() = %q, want %q", tabGot, want)
	}
}

func TestGraphQL(t *testing.T) {
	t.Parallel()

	got, err := GraphQL("query {\n# hi\na { b }\n}")
	if err != nil {
		t.Fatalf("GraphQL() error = %v", err)
	}
	if want := "query {\n\ta {\n\t\tb\n\t}\n}\n"; got != want {
		t.Fatalf("GraphQL() = %q, want %q", got, want)
	}
	withOpts, err := GraphQLWithOptions("query {\n# hi\na { b }\n}", "  ", true)
	if err != nil {
		t.Fatalf("GraphQLWithOptions() error = %v", err)
	}
	if !strings.Contains(withOpts, "# hi") || !strings.Contains(withOpts, "\n  a {\n    b\n") {
		t.Fatalf("GraphQLWithOptions() = %q", withOpts)
	}
	if _, err := GraphQL("query {"); err == nil {
		t.Fatal("expected error for invalid GraphQL")
	}
}

func TestXML(t *testing.T) {
	t.Parallel()

	const sample = "<a><!-- <c/> --></a>"
	if got, want := XML(sample), "\t\n\t<a>\n\t  <!-- <c/> -->\n\t</a>"; got != want {
		t.Fatalf("XML() = %q, want %q", got, want)
	}
	nested := XMLWithOptions(sample, "", "  ", true)
	if nested == XMLWithOptions(sample, "", "  ", false) {
		t.Fatalf("expected nested XML to differ, got %q", nested)
	}
}

func TestHTML(t *testing.T) {
	t.Parallel()

	const script = "<script>\n  if (x < 2) {\n      x = 42\n  }\n</script>"
	const module = "<SCRIPT type=\"module\">\n\tif (ok) {\n\t\trun()\n\t}\n  </SCRIPT>"
	for _, tt := range []struct {
		name, input, want string
	}{
		{"ordinary_html", "<div><p>hi</p></div>", "<div>\n  <p>\n    hi\n  </p>\n</div>"},
		{"script", script, script},
		{"nested_script", "<section>" + module + "<p>hi</p></section>", "<section>\n  " + module + "\n  <p>\n    hi\n  </p>\n</section>"},
		{"pre", "<pre>  a\n    b</pre>", "<pre>  a\n    b</pre>"},
		{"textarea", "<textarea>  a\n    b</textarea>", "<textarea>  a\n    b</textarea>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := HTML(tt.input); got != tt.want {
				t.Fatalf("HTML() = %q, want %q", got, tt.want)
			}
		})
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
