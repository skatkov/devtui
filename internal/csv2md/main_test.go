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

func TestConvertEscapesBareCarriageReturn(t *testing.T) {
	got := Convert("", [][]string{{"note"}, {"one\rtwo"}}, false)
	if got[2] != "| one<br>two | " {
		t.Errorf("Convert() row = %q", got[2])
	}
}

func TestConvertKeepsBackslashesBeforeLineBreaks(t *testing.T) {
	got := Convert("", [][]string{{"a", "b"}, {"x\\\ny", "x\\\\\ny"}}, false)
	if want := `| x\\<br>y | x\\\\<br>y | `; got[2] != want {
		t.Errorf("Convert() row = %q, want %q", got[2], want)
	}
}

func TestConvertAlignedMeasuresEscapedCells(t *testing.T) {
	got := Convert("", [][]string{{"cmd"}, {"a|b"}}, true)
	want := []string{"| cmd  | ", "| ---- | ", `| a\|b | `}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Convert() = %q, want %q", got, want)
	}
}
