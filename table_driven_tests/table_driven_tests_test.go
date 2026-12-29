package tabledriventests

import "testing"

func TestParsePort(t *testing.T) {
	cases := []struct {
		name, input string
		want        uint16
		wantErr     bool
	}{
		{"http", "80", 80, false},
		{"min", "1", 1, false},
		{"max", "65535", 65535, false},
		{"zero", "0", 0, true},
		{"overflow", "65536", 0, true},
		{"negative", "-1", 0, true},
		{"text", "https", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParsePort(tc.input)
			if got != tc.want || (err != nil) != tc.wantErr {
				t.Errorf("ParsePort(%q) = (%d, %v), want (%d, error=%t)", tc.input, got, err, tc.want, tc.wantErr)
			}
		})
	}
}
