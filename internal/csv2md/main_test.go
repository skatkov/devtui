package csv2md

import (
	"reflect"
	"slices"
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

func TestConvert(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		header  string
		records [][]string
		aligned bool
		want    []string
	}{
		{
			name:    "table without header",
			records: [][]string{{"a", "b"}, {"c", "d"}, {"e", "f"}},
			want:    []string{"| a | b | ", "| --- | --- | ", "| c | d | ", "| e | f | "},
		},
		{
			name:    "header is trimmed",
			header:  " \tT\r\n",
			records: [][]string{{"a"}},
			want:    []string{"# T", "", "| a | ", "| --- | "},
		},
		{
			name:    "blank header is dropped",
			header:  " \t\r\n",
			records: [][]string{{"a"}},
			want:    []string{"| a | ", "| --- | "},
		},
		{
			name:   "header without records",
			header: "Title",
			want:   []string{"# Title", ""},
		},
		{
			name: "no header and no records",
			want: nil,
		},
		{
			name:    "aligned columns",
			records: [][]string{{"name", "x", "abc"}, {"alexander", "y", "z"}},
			aligned: true,
			want: []string{
				"| name      | x | abc | ",
				"| --------- | --- | --- | ",
				"| alexander | y | z   | ",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := Convert(tt.header, tt.records, tt.aligned)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("Convert() = %q, want %q", got, tt.want)
			}
		})
	}
}
