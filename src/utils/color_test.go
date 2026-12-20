package utils

import "testing"

func TestParseColor(t *testing.T) {
	tests := []struct{ in, hex string }{
		{"1db954", "1db954"},
		{"#1db954", "1db954"},
		{"#fff", "ffffff"},
		{"40,50,60", "28323c"},
		{"40, 50, 60", "28323c"},
		{" 40 , 50 , 60 ", "28323c"},
	}
	for _, tt := range tests {
		if got := ParseColor(tt.in).Hex(); got != tt.hex {
			t.Errorf("ParseColor(%q) = %s, want %s", tt.in, got, tt.hex)
		}
	}
}

func TestParseColorFromEnv(t *testing.T) {
	t.Setenv("SPICETIFY_TEST_COLOR", "#123456")
	if got := ParseColor("${SPICETIFY_TEST_COLOR}").Hex(); got != "123456" {
		t.Errorf("got %s, want 123456", got)
	}
}
