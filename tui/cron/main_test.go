package cron

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/uitest"
)

func TestValidateCronExpression(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{"every five minutes", "*/5 * * * *", ""},
		{"fixed time", "30 4 1 * *", ""},
		{"not a cron expression", "hello", "invalid cron expression format"},
		{"out of range minute", "99 * * * *", "invalid cron expression: failed to parse CRON expression"},
		{"sunday as zero", "0 0 * * 0", ""},
		{"range with step", "0-30/5 * * * *", ""},
		{"list of numbers", "0 9,17 * * *", ""},
		{"list of names", "0 9 * * MON,WED,FRI", ""},
		{"list of lowercase names", "0 9 * * mon,wed,fri", ""},
		{"list of name ranges", "0 9 * * MON-WED,FRI", ""},
		{"list of months", "0 9 * JAN,MAR *", ""},
		{"list of month ranges", "0 9 * JAN-MAR,JUN-AUG *", ""},
		{"month repeated in list", "0 9 * JAN,FEB,JAN *", ""},
		{"names with seconds and year", "0 0 9 * jan mon 2027", ""},
		{"names with seconds", "0 0 9 * jan mon", ""},
		{"names with year", "0 9 * jan mon 2027", ""},
		{"too few fields", "0 9 * *", "invalid cron expression format"},
		{"too many fields", "0 0 9 * * * 2027 *", "invalid cron expression format"},
		{"last weekday by name", "0 9 * * FRIL", ""},
		{"list of ranges", "0 0 1-5,10-15 * *", ""},
		{"list of numbers and ranges", "0 9 * * 1,3-5", ""},
		{"list with trailing comma", "0 9, * * *", "invalid cron expression format"},
		{"list with empty entry", "0 9,,17 * * *", "invalid cron expression format"},
		{"list of steps", "*/5,*/10 * * * *", "invalid cron expression format"},
		{"list with step", "0 9 * * MON,WED/2", "invalid cron expression format"},
		{"list with wildcard", "0 9 * * *,MON", "invalid cron expression format"},
		{"list with question mark", "0 9 * * ?,MON", "invalid cron expression format"},
		{"list with hash", "0 9 * * MON#1,WED#2", "invalid cron expression format"},
		{"list with L offset", "0 9 L-2,15 * *", "invalid cron expression format"},
		{"list with day L", "0 9 * * MON,FRIL", "invalid cron expression format"},
		{"day name in hours", "0 9,MON * * *", "invalid cron expression format"},
		{"day name in months", "0 9 * MON *", "invalid cron expression format"},
		{"month name in weekdays", "0 9 * * JAN", "invalid cron expression format"},
		{"unknown name in list", "0 9 * JAN,XYZ *", "invalid cron expression format"},
		{"incomplete name", "0 9 * J *", "invalid cron expression format"},
		{"last day as month", "0 9 * L *", "invalid cron expression format"},
		{"trailing garbage", "*/5 * * * *.", "invalid cron expression format"},
		{"unsupported macro", "@daily", "invalid cron expression format"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateCronExpression(tt.input)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validateCronExpression(%q) = %v, want nil", tt.input, err)
				}
				return
			}
			if err == nil || !strings.HasPrefix(err.Error(), tt.wantErr) {
				t.Fatalf("validateCronExpression(%q) = %v, want prefix %q", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestDescribeCron(t *testing.T) {
	t.Parallel()

	desc, err := describeCron("*/5 * * * *")
	if err != nil {
		t.Fatalf("describeCron() error = %v", err)
	}
	if desc != "Every 5 minutes" {
		t.Errorf("expected %q, got %q", "Every 5 minutes", desc)
	}

	desc, err = describeCron("0 9 * jan,MAR mon-wed,FRI", displayOptions...)
	if err != nil {
		t.Fatalf("describeCron() error = %v", err)
	}
	if want := "At 09:00, only on Monday through Wednesday and Friday, only in January and March"; desc != want {
		t.Errorf("expected %q, got %q", want, desc)
	}

	desc, err = describeCron("0 9 * * FRIL", displayOptions...)
	if err != nil {
		t.Fatalf("describeCron() error = %v", err)
	}
	if want := "At 09:00, on the last Friday of the month"; desc != want {
		t.Errorf("expected %q, got %q", want, desc)
	}

	if _, err := describeCron("99 * * * *"); err == nil {
		t.Error("expected error for out of range minute")
	}
}

func TestDescriptionUsesTwentyFourHourTime(t *testing.T) {
	t.Parallel()

	m := newTestModel(24)
	m.cronExpression = "30 14 * * *"
	want := strings.Repeat(" ", 20) + "At 14:30"
	if got := stripANSI(m.description()); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestDescriptionEmptyForInvalidExpression(t *testing.T) {
	t.Parallel()

	m := newTestModel(24)
	m.cronExpression = "99 * * * *"
	if got := m.description(); got != "" {
		t.Errorf("expected empty description, got %q", got)
	}
}

func TestDescriptionNamesWeekdaysFromSunday(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
	}{
		{"0 0 * * 0", "At 00:00, only on Sunday"},
		{"0 0 * * 1-5", "At 00:00, Monday through Friday"},
		{"0 0 * * 6", "At 00:00, only on Saturday"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			m := newTestModel(24)
			m.cronExpression = tt.input
			if got := stripANSI(m.description()); !strings.Contains(got, tt.want) {
				t.Errorf("description() for %q = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestViewFillsWindowHeight(t *testing.T) {
	t.Parallel()

	for _, height := range []int{24, 40} {
		m := newTestModel(height)
		view := m.View()
		if got := lipgloss.Height(view.Content); got != height {
			t.Errorf("expected view height %d, got %d", height, got)
		}
		if !view.AltScreen {
			t.Error("expected alt screen view")
		}
		if !strings.Contains(view.Content, Title) {
			t.Errorf("expected view to contain title %q", Title)
		}
	}
}

func TestViewLayout(t *testing.T) {
	t.Parallel()

	m := newTestModel(14)
	m = uitest.Batch(m, m.Init()).(*CronModel)
	content := stripANSI(m.View().Content)
	lines := strings.Split(content, "\n")
	if len(lines) != 14 {
		t.Fatalf("expected 14 lines, got %d: %q", len(lines), content)
	}
	if !strings.HasPrefix(lines[3], "  ┃ Cron Expression") {
		t.Errorf("expected form below header, got %q", lines[3])
	}
	if got := strings.Count(content, "enter submit"); got != 1 {
		t.Errorf("expected help once, got %d times", got)
	}
	if !strings.HasPrefix(lines[12], "  enter submit") {
		t.Errorf("expected help at the bottom, got %q", lines[12])
	}
}

func TestViewUsesBoldTitles(t *testing.T) {
	t.Parallel()

	m := newTestModel(24)
	if got := m.View().Content; !strings.Contains(got, "\x1b[1m"+Title) {
		t.Errorf("expected bold module title, got %q", got)
	}

	m.Form.State = huh.StateCompleted
	if got := m.View().Content; !strings.Contains(got, "\x1b[1;38;2;255;105;180m*/5 * * * *") {
		t.Errorf("expected bold expression, got %q", got)
	}
}

func TestViewShowsCompletedDescription(t *testing.T) {
	t.Parallel()

	m := newTestModel(24)
	m.cronExpression = "30 14 * * *"
	m.Form.State = huh.StateCompleted
	got := stripANSI(m.View().Content)
	if !strings.Contains(got, "30 14 * * *") || !strings.Contains(got, "At 14:30") {
		t.Errorf("expected expression and description, got %q", got)
	}
}

func TestViewShowsCompletedParseError(t *testing.T) {
	t.Parallel()

	m := newTestModel(24)
	m.cronExpression = "99 * * * *"
	m.Form.State = huh.StateCompleted
	got := stripANSI(m.View().Content)
	lines := strings.Split(got, "\n")
	if len(lines) != 5 {
		t.Fatalf("expected padded error on 5 lines, got %q", got)
	}
	if !strings.HasPrefix(lines[2], "  Error parsing cron expression: ") {
		t.Errorf("expected padded parse error, got %q", lines[2])
	}
}

func TestTypingUpdatesExpression(t *testing.T) {
	t.Parallel()

	m := newTestModel(24)
	m = uitest.Batch(m, m.Init()).(*CronModel)
	m = uitest.Update(m, uitest.Key(tea.KeyBackspace)).(*CronModel)
	if m.cronExpression != "*/5 * * * " {
		t.Errorf("expected %q, got %q", "*/5 * * * ", m.cronExpression)
	}
}

var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func newTestModel(height int) *CronModel {
	common := &ui.CommonModel{Width: 80, Height: height}
	common.Styles = ui.NewStyle()
	return NewCronModel(common)
}
