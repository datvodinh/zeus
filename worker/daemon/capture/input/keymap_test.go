package input

import "testing"

func TestEveryCodeIsUniquePerPlatform(t *testing.T) {
	t.Parallel()
	mac, win := map[uint16]uint16{}, map[uint16]uint16{}
	for usage, c := range codes {
		if u, ok := mac[c.Mac]; ok && c.Mac != NoMac {
			t.Errorf("macOS code %#x for both %#x and %#x", c.Mac, u, usage)
		}
		if u, ok := win[c.Win]; ok {
			t.Errorf("Windows scan code %#x for both %#x and %#x", c.Win, u, usage)
		}
		mac[c.Mac], win[c.Win] = usage, usage
	}
}

func TestKnownKeys(t *testing.T) {
	t.Parallel()
	for usage, want := range map[uint16]Codes{
		0x04: {0x00, 0x1E}, 0x28: {0x24, 0x1C}, 0x52: {0x7E, 0xE048}, usageLeftMeta: {0x37, 0xE05B},
	} {
		if codes[usage] != want {
			t.Errorf("%#x: got %+v, want %+v", usage, codes[usage], want)
		}
	}
}
