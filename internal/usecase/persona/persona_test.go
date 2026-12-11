package persona

import (
	"strings"
	"testing"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
)

// Every persona must answer every error the default persona does, in its own voice.
func TestEveryPersonaCoversEveryError(t *testing.T) {
	for _, persona := range All() {
		for code := range Default().Errors {
			pool, ok := persona.Errors[code]
			if !ok || len(pool.Messages) == 0 {
				t.Errorf("persona %q has no message for error code %d", persona.ID, code)
			}
		}
		if len(persona.Deleted) == 0 || persona.Name == "" || persona.Description == "" || persona.HelpIntro == "" || persona.Selected == "" {
			t.Errorf("persona %q is missing a required text", persona.ID)
		}
	}
}

// An ID, name or alias picks exactly one persona.
func TestPersonaChoicesAreUnique(t *testing.T) {
	seen := map[string]ID{}
	for _, persona := range All() {
		choices := append([]string{string(persona.ID), strings.ToLower(persona.Name)}, persona.Aliases...)
		for _, choice := range choices {
			if owner, dup := seen[choice]; dup && owner != persona.ID {
				t.Errorf("choice %q picks both %q and %q", choice, owner, persona.ID)
			}
			seen[choice] = persona.ID
		}
	}
}

func TestFind(t *testing.T) {
	tests := []struct {
		choice string
		want   ID
		ok     bool
	}{
		{choice: "direct", want: DirectID, ok: true},
		{choice: "Frankie", want: FrankieID, ok: true},
		{choice: "none", want: DirectID, ok: true},
		{choice: "off", want: DirectID, ok: true},
		{choice: "on", want: FrankieID, ok: true},
		{choice: "1", want: DirectID, ok: true},
		{choice: "2", want: FrankieID, ok: true},
		{choice: "99", ok: false},
		{choice: "pirate", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.choice, func(t *testing.T) {
			got, ok := Find(tt.choice)
			if ok != tt.ok || (ok && got.ID != tt.want) {
				t.Fatalf("Find(%q) = %v, %v; want %q, %v", tt.choice, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestOfFallsBackToDefault(t *testing.T) {
	if got := Of(nil); got.ID != DefaultID {
		t.Fatalf("Of(nil) = %q, want default", got.ID)
	}
	if got := Of(&domain.User{Persona: "retired-persona"}); got.ID != DefaultID {
		t.Fatalf("Of(unknown) = %q, want default", got.ID)
	}
	if got := Of(&domain.User{Persona: string(DirectID)}); got.ID != DirectID {
		t.Fatalf("Of(direct) = %q, want direct", got.ID)
	}
}

func TestPickUsesPersonaVoice(t *testing.T) {
	picker := NewPicker()
	errCode := constant.ErrReportNotFound

	direct := picker.Pick("jid", errCode, string(DirectID))
	want := frankieErrors[errCode.Code].Emoji + " " + directErrorMessages[errCode.Code]
	if direct != want {
		t.Fatalf("Pick direct = %q, want %q", direct, want)
	}

	frankie := picker.Pick("jid", errCode, string(FrankieID))
	found := false
	for _, message := range frankieErrors[errCode.Code].Messages {
		if strings.HasSuffix(frankie, message) {
			found = true
		}
	}
	if !found {
		t.Fatalf("Pick frankie = %q, not from Frankie's pool", frankie)
	}

	if ack := picker.PickAck("jid", string(DirectID)); ack != "" {
		t.Fatalf("PickAck direct = %q, want no ack", ack)
	}
	if ack := picker.PickAck("jid", string(FrankieID)); ack == "" {
		t.Fatal("PickAck frankie is empty")
	}
	if deleted := picker.PickDeleted("jid", string(DirectID)); deleted != Direct.Deleted[0] {
		t.Fatalf("PickDeleted direct = %q", deleted)
	}
}

func TestVoice(t *testing.T) {
	if Direct.Voice() != nil {
		t.Fatal("Direct should have no quip voice")
	}
	if voice := Frankie.Voice(); voice == nil || voice.Key != string(FrankieID) {
		t.Fatalf("Frankie voice = %+v", voice)
	}
}

// Every persona's "not understood" reply points to help, the way out for a confused user.
func TestInvalidRequestPointsToHelp(t *testing.T) {
	for _, persona := range All() {
		for _, message := range persona.Errors[constant.ErrInvalidRequest.Code].Messages {
			if !strings.Contains(message, "*help*") {
				t.Errorf("persona %q invalid request message does not mention *help*: %q", persona.ID, message)
			}
		}
	}
}
