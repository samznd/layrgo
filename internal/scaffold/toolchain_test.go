package scaffold

import "testing"

func TestCheckToolchain(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		goVersion string
		wantErr   bool
	}{
		// net/http method patterns land in Go 1.22.
		{"go1.21.13", true},
		{"go1.20", true},
		{"go1.22.0", false},
		{"go1.23.4", false},
		{"go1.25.1", false},
		// Unparseable versions are let through.
		{"devel +abc1234", false},
		{"", false},
		{"go2.0.0", false},
	} {
		err := checkToolchain(tc.goVersion)
		if tc.wantErr != (err != nil) {
			t.Errorf("checkToolchain(%q) = %v, want error %t", tc.goVersion, err, tc.wantErr)
		}
	}
}

func TestGoMinor(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in     string
		want   int
		wantOK bool
	}{
		{"go1.23.4", 23, true},
		{"go1.22", 22, true},
		{"go1.21.13", 21, true},
		{"go1.25rc1", 25, true},
		{"go2.0.0", 0, false},
		{"devel +abc", 0, false},
		{"", 0, false},
		{"go1.", 0, false},
	} {
		got, ok := goMinor(tc.in)
		if ok != tc.wantOK || got != tc.want {
			t.Errorf("goMinor(%q) = (%d, %t), want (%d, %t)", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}
}
