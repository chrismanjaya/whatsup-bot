package config

import "testing"

func TestLoadWebURL(t *testing.T) {
	tests := []struct {
		url        string
		wantURL    string // empty when rejected
		wantSecure bool
	}{
		{url: "", wantURL: defaultWebURL},
		{url: "https://app.example.com/", wantURL: "https://app.example.com", wantSecure: true},
		{url: "http://127.0.0.1:9000", wantURL: "http://127.0.0.1:9000"},
		{url: "http://app.example.com"},
		{url: "app.example.com"},
		{url: "https://app.example.com/web"},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			t.Setenv("WEB_URL", tt.url)
			cfg, err := LoadWeb()
			if (err == nil) != (tt.wantURL != "") || cfg.URL != tt.wantURL || cfg.IsSecure != tt.wantSecure {
				t.Fatalf("got %+v, %v", cfg, err)
			}
		})
	}
}
