package check

import (
	"testing"

	"github.com/ZachCurry13/isoshelf/internal/sniff"
)

func TestBootCheck(t *testing.T) {
	for _, tc := range []struct {
		name string
		it   Item
		warn bool
	}{
		{"fine", Item{Path: "a.iso", Size: 5 << 20, Kind: sniff.ISO}, false},
		{"empty", Item{Path: "a.iso", Size: 0, Kind: sniff.Unknown}, true},
		{"an error page saved as an iso", Item{Path: "a.ISO", Size: 9000, Kind: sniff.Unknown}, true},
		{"a disk image of any kind is left alone", Item{Path: "a.img", Size: 9000, Kind: sniff.Unknown}, false},
		{"already flagged as not bootable", Item{Path: "a.iso", Size: 0, Status: NotBootable}, false},
		{"a missing file has no path", Item{Size: 0}, false},
	} {
		if got := bootCheck(tc.it) != ""; got != tc.warn {
			t.Errorf("%s: warned = %v, want %v", tc.name, got, tc.warn)
		}
	}
}
