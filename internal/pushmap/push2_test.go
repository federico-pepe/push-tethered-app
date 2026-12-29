package pushmap

import "testing"

// Push 2's CC numbers, from Ableton's own Push2-map.json
// (github.com/Ableton/push-interface): buttons and encoders.
var push2CCs = []byte{
	3, 9, 14, 15, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35,
	36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53,
	54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 71, 72, 73, 74, 75, 76, 77, 78,
	79, 85, 86, 87, 88, 89, 90, 102, 103, 104, 105, 106, 107, 108, 109,
	110, 111, 112, 113, 116, 117, 118, 119,
}

func TestPush2NamesExactlyItsOwnControls(t *testing.T) {
	want := map[byte]bool{}
	for _, cc := range push2CCs {
		want[cc] = true
	}
	for cc := 0; cc < 128; cc++ {
		if n, ok := ButtonNameFor(Push2, byte(cc)); ok != want[byte(cc)] {
			t.Errorf("CC %d: name %q, known %v, want known %v", cc, n, ok, want[byte(cc)])
		}
	}
}

func TestPush2ButtonsThatDifferFromPush3(t *testing.T) {
	for cc, want := range map[byte][2]string{ // Push 2, Push 3
		28: {"Master", "Select (main)"},
		29: {"Stop Clip", "Stop Clips"},
		52: {"Add Device", ""},
		53: {"Add Track", ""},
		87: {"New", ""},
	} {
		p2, _ := ButtonNameFor(Push2, cc)
		p3, _ := ButtonNameFor(Push3, cc)
		if p2 != want[0] || p3 != want[1] {
			t.Errorf("CC %d = (%q, %q), want (%q, %q)", cc, p2, p3, want[0], want[1])
		}
	}
}
