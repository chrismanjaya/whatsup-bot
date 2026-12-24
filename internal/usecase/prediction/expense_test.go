package prediction

import "testing"

func TestParseAmount(t *testing.T) {
	for text, want := range map[string]int64{
		"45000": 45000, " 45.000 ": 45000, "45RB": 45000, "Rp 1,5jt": 1500000, "500": 500,
		"": 0, "0": 0, "-5": 0, "45 ribu lima": 0, "1.5": 0, "99999999999999999999": 0,
	} {
		if got, ok := ParseAmount(text); got != want || ok != (want > 0) {
			t.Errorf("ParseAmount(%q) = %d, %v; want %d", text, got, ok, want)
		}
	}
}
