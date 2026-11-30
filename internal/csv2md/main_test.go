package csv2md

import (
	"reflect"
	"testing"
)

func TestConvertEscapesPipesAndLineBreaks(t *testing.T) {
	records := [][]string{{"cmd", "note"}, {"ls | wc", "multi\nline"}}
	want := []string{"| cmd | note | ", "| --- | --- | ", `| ls \| wc | multi<br>line | `}

	if got := Convert("", records, false); !reflect.DeepEqual(got, want) {
		t.Errorf("Convert() = %q, want %q", got, want)
	}
}
