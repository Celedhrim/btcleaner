package transmission

import "testing"

func TestNormalizeTracker(t *testing.T) {
	privateMulti := []string{
		"https://announce.private-example.org/announce/abc",
		"https://tk.private-example.net/announce/abc",
	}
	publicMulti := []string{
		"udp://tracker.opentrackr.org:1337/announce",
		"udp://open.stealth.si:80/announce",
	}

	tests := []struct {
		name           string
		trackers       []string
		isPrivate      bool
		hasPrivateFlag bool
		want           string
	}{
		{"private with backup trackers", privateMulti, true, true, "announce.private-example.org"},
		{"public with multiple trackers", publicMulti, false, true, "public-tracker"},
		{"public with single tracker", publicMulti[:1], false, true, "public-tracker"},
		{"private with port", []string{"http://Tracker.Example.com:8080/a"}, true, true, "tracker.example.com"},
		{"no flag, multiple trackers", privateMulti, false, false, "public-tracker"},
		{"no flag, single tracker", privateMulti[:1], false, false, "announce.private-example.org"},
		{"no trackers", nil, true, true, "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeTracker(tt.trackers, tt.isPrivate, tt.hasPrivateFlag); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
