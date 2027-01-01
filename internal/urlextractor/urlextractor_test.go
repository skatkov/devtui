package urlextractor

import (
	"reflect"
	"testing"
)

func TestExtract(t *testing.T) {
	t.Parallel()

	sample := "Visit https://example.com, example.org, https://example.com, and http://test.dev"

	if got, want := Extract(sample, false), []string{"https://example.com", "example.org", "http://test.dev"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Extract(relaxed) = %v, want %v", got, want)
	}
	if got, want := Extract(sample, true), []string{"https://example.com", "http://test.dev"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Extract(strict) = %v, want %v", got, want)
	}
	if got := Extract("no links here", false); len(got) != 0 {
		t.Fatalf("Extract(none) = %v, want empty", got)
	}
}
