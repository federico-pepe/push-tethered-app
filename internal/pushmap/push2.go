package pushmap

import "encoding/json"

// Push 2 control-surface map, measured on hardware 2026-08-16 (§11).
//
// Most of Push 2 matches the core/push3 CC table exactly — screen rows, scene
// column, transport, modes, views, encoders. Only the entries below differ, so
// this file holds *deltas*, not a second full table. Use ButtonNameFor.
//
// Coverage: Push 2 75/76 CC and 12/14 touch notes; Push 3 87/87 and 13/13,
// both with zero unknowns (§10.6, §12).

// Push 2 controls that core/push3's table does not describe correctly.
//
// Note CC 15 and CC 111 exist on BOTH devices but mean different things — see
// push3Extra. A mapping engine must resolve CC numbers per device, not globally.
var push2Extra = map[byte]string{
	15:  "Swing encoder turn", // relative encoder; on Push 3 this CC is a button
	28:  "Master",             // same CC as Push 3's "Select (main)"
	29:  "Stop Clip",          // same CC as Push 3's "Stop Clips"
	52:  "Add Device",         // not on Push 3
	53:  "Add Track",          // not on Push 3
	87:  "New",                // Push 3 uses CC 92 for New
	111: "Browse",             // Push 3 uses this CC for the volume encoder press
}

// push3Extra holds Push 3 controls that core/push3's own table omits.
//
// Both were identified 2026-08-16 by their touch sensors bracketing the press:
// note 10 (tempo wheel touch) went on, CC 15 pressed and released, note 10 went
// off — and likewise note 8 (volume wheel touch) around CC 111. The touch
// sensor proves which physical control a button belongs to without relying on
// press order (§12).
var push3Extra = map[byte]string{
	15:  "Tempo encoder press",
	111: "Volume encoder press",
}

// push2Absent lists Push 3 CCs that Push 2 has no control for. Derived from
// Push 3 having these controls physically and Push 2 not; it is not a claim
// that each was individually probed on Push 2 and found silent.
//
// Checked 2026-12-29 against Ableton's Push2-map.json
// (github.com/Ableton/push-interface): the names now cover exactly the CCs
// listed there. Until then 52 and 53 were wrongly named Master and Stop Clip,
// and 32, 33, 34 and 65 were wrongly given Push 3's names. 28, 29, 52 and 53
// were then confirmed by pressing them on a Push 2.
var push2Absent = map[byte]bool{
	32: true, // Add
	33: true, // Swap
	34: true, // Session View
	65: true, // Capture
	70: true, // jog wheel turn
	80: true, // Set
	81: true, // Help
	82: true, // Save
	83: true, // Lock
	91: true, // D-Pad centre
	92: true, // New (Push 2 uses 87)
	93: true, // jog click left
	94: true, // jog press
	95: true, // jog click right
}

// Device identifies which Push a name lookup is for.
type Device int

const (
	Push3 Device = iota // the default; core/push3's table applies as written
	Push2
)

func (d Device) String() string {
	if d == Push2 {
		return "Push 2"
	}
	return "Push 3"
}

// MarshalJSON encodes as the same "Push 2"/"Push 3" string String() returns,
// rather than the underlying int — this type crosses into JSON as part of
// midi.PortRef and midi.Unit, bound to the pushapp-ui frontend, where a raw
// 0/1 would be meaningless without a copy of this enum on the JS side.
func (d Device) MarshalJSON() ([]byte, error) {
	return []byte(`"` + d.String() + `"`), nil
}

// UnmarshalJSON parses MarshalJSON's own "Push 2"/"Push 3" string form back
// into the enum. Needed because midi.PortRef round-trips through
// pushapp-ui's frontend — Overview sends one out, the user picks it, and
// Connect decodes the same shape back — so this type must be as decodable as
// it is encodable, not encode-only.
func (d *Device) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s == "Push 2" {
		*d = Push2
	} else {
		*d = Push3
	}
	return nil
}

// DeviceFromPortName infers the device from a MIDI port name such as
// "Ableton Push 2 Live Port". Defaults to Push 3.
func DeviceFromPortName(name string) Device {
	if containsFold(name, "push 2") {
		return Push2
	}
	return Push3
}

func containsFold(s, sub string) bool {
	if len(sub) > len(s) {
		return false
	}
	lower := func(b byte) byte {
		if b >= 'A' && b <= 'Z' {
			return b + 32
		}
		return b
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		ok := true
		for j := 0; j < len(sub); j++ {
			if lower(s[i+j]) != lower(sub[j]) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// ButtonNameFor returns the control name for a CC on the given device.
func ButtonNameFor(d Device, cc byte) (string, bool) {
	if d == Push2 {
		if n, ok := push2Extra[cc]; ok {
			return n, true
		}
		if push2Absent[cc] {
			return "", false
		}
		return ButtonName(cc)
	}
	if n, ok := push3Extra[cc]; ok {
		return n, true
	}
	return ButtonName(cc)
}

// Push2TouchNames are the touch sensors Push 2 has that Push 3 does not.
//
// Push 2's touch notes run contiguously 0-10: encoders 1-8 = 0-7, master volume
// = 8, **Swing = 9**, Tempo = 10, touch strip = 12. Push 3 dropped the Swing
// encoder and left note 9 unassigned — which is exactly the gap that made the
// upstream "encoders are notes 1-8" numbering look plausible (§8.8). The two
// devices explain each other.
var push2TouchExtra = map[byte]string{
	9: "Swing encoder touch",
}

// TouchNameFor returns the touch-sensor name for a note on the given device.
func TouchNameFor(d Device, note byte) (string, bool) {
	if d == Push2 {
		if n, ok := push2TouchExtra[note]; ok {
			return n, true
		}
	}
	return TouchName(note)
}

// IsRelativeEncoderCCFor reports whether a CC carries a relative encoder delta
// on the given device.
//
// CC 15 is the reason this is device-scoped rather than a single predicate: on
// Push 2 it is the Swing encoder (values 1-4, never 0), on Push 3 it is the
// tempo encoder's push-button (0/127). Treating it globally as an encoder would
// decode Push 3 button presses as a +127 jump.
func IsRelativeEncoderCCFor(d Device, cc byte) bool {
	if d == Push2 {
		if cc == 15 {
			return true
		}
		if cc == 70 { // no jog wheel on Push 2
			return false
		}
	}
	return IsRelativeEncoderCC(cc)
}
