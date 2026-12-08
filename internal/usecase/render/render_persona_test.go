package render

import "testing"

var testPersonaOptions = []PersonaOption{
	{Number: 1, ID: "direct", Name: "Direct", Description: "Short, factual replies."},
	{Number: 2, ID: "frankie", Name: "Frankie", Description: "A lab creature.", IsCurrent: true},
}

func TestRenderPersonaMenu(t *testing.T) {
	got := RenderPersonaMenu(testPersonaOptions, "")
	want := "🎭 *Persona*\n" +
		"Choose how I talk to you:\n" +
		"\n" +
		"1. *Direct*\n" +
		"Short, factual replies.\n" +
		"\n" +
		"2. *Frankie* ✅ _current_\n" +
		"A lab creature.\n" +
		"\n" +
		"Send _persona <name>_ or _persona <number>_, e.g. _persona direct_\n"

	if len(got) != 1 || got[0].Text != want {
		t.Fatalf("menu =\n%+v\nwant\n%q", got, want)
	}
}

func TestRenderPersonaMenuUnknownChoice(t *testing.T) {
	got := RenderPersonaMenu(testPersonaOptions, "pirate")
	wantPrefix := "There's no persona called _pirate_.\n\n🎭 *Persona*"

	if len(got) != 1 || len(got[0].Text) < len(wantPrefix) || got[0].Text[:len(wantPrefix)] != wantPrefix {
		t.Fatalf("menu = %+v, want prefix %q", got, wantPrefix)
	}
}
