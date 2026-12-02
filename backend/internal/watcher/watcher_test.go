package watcher

import "testing"

func TestFindLibraryForPath(t *testing.T) {
	w := &Watcher{libraries: map[int64][]string{
		1: {"/media"},
		2: {"/media5/"},
		4: {"/media3"},
	}}

	tests := []struct {
		name string
		path string
		want int64
	}{
		{"file in root", "/media/a.mkv", 1},
		{"file in subfolder", "/media/friends/Season 04/a.mkv", 1},
		{"root that starts with another root", "/media3/1. Nhạc Việt/a.flac", 4},
		{"root saved with trailing slash", "/media5/a.mkv", 2},
		{"sibling of a root", "/media2/a.mkv", 0},
		{"outside every root", "/srv/a.mkv", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Map order is random, so repeat to catch a wrong match that only
			// happens on some iterations.
			for range 50 {
				if got := w.findLibraryForPath(tt.path); got != tt.want {
					t.Fatalf("findLibraryForPath(%q) = %d, want %d", tt.path, got, tt.want)
				}
			}
		})
	}
}
