package render

import (
	"strings"
	"testing"
)

func TestRenderHelp(t *testing.T) {
	tests := []struct {
		name        string
		intro       string
		isGroup     bool
		contains    []string
		notContains []string
	}{
		{
			name:        "private chat",
			intro:       "⚡ Frankie here, bos!",
			contains:    []string{"⚡ Frankie here, bos!", "now *Frankie*", "Send _persona_", "*Summary*"},
			notContains: []string{"Split the bill", "Settle up"},
		},
		{
			name:     "group",
			intro:    "*Features*",
			isGroup:  true,
			contains: []string{"*Features*", "Split the bill", "Settle up"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replies := RenderHelp(tt.intro, "Frankie", tt.isGroup)
			if len(replies) != 1 {
				t.Fatalf("got %d replies, want 1", len(replies))
			}

			text := replies[0].Text
			if !strings.HasPrefix(text, tt.intro) {
				t.Errorf("help should open with the intro:\n%s", text)
			}
			for _, want := range tt.contains {
				if !strings.Contains(text, want) {
					t.Errorf("help text missing %q:\n%s", want, text)
				}
			}
			for _, unwanted := range tt.notContains {
				if strings.Contains(text, unwanted) {
					t.Errorf("help text should not contain %q:\n%s", unwanted, text)
				}
			}
		})
	}
}
