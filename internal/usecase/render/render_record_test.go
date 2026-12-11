package render

import "testing"

func TestRenderRecordAccepted(t *testing.T) {
	tests := []struct {
		name     string
		ack      string
		isSilent bool
		want     []Reply
	}{
		{name: "record with ack", ack: "noted!", want: []Reply{{Reaction: ReactionPending}, {Text: "noted!"}}},
		{name: "record without ack", want: []Reply{{Reaction: ReactionPending}}},
		{name: "silent message only keeps typing", ack: "noted!", isSilent: true, want: []Reply{{KeepTyping: true}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RenderRecordAccepted(tt.ack, tt.isSilent)
			if len(got) != len(tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			for i := range got {
				if got[i].Text != tt.want[i].Text || got[i].Reaction != tt.want[i].Reaction || got[i].KeepTyping != tt.want[i].KeepTyping {
					t.Fatalf("reply %d = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}
