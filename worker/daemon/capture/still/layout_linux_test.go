package still

import (
	"testing"

	"github.com/jezek/xgb/xproto"
)

func TestOnlyBlueFirst32BitLittleEndianScreensAreRead(t *testing.T) {
	t.Parallel()
	good := func() (*xproto.SetupInfo, *xproto.ScreenInfo) {
		scr := &xproto.ScreenInfo{
			RootDepth: 24, RootVisual: 7,
			AllowedDepths: []xproto.DepthInfo{{Depth: 24, Visuals: []xproto.VisualInfo{{VisualId: 7, RedMask: 0xff0000, GreenMask: 0xff00, BlueMask: 0xff}}}},
		}
		return &xproto.SetupInfo{ImageByteOrder: xproto.ImageOrderLSBFirst, PixmapFormats: []xproto.Format{{Depth: 24, BitsPerPixel: 32}}}, scr
	}
	if s, c := good(); checkLayout(s, c) != nil {
		t.Fatal("the usual layout was refused")
	}
	for name, bend := range map[string]func(*xproto.SetupInfo, *xproto.ScreenInfo){
		"big endian":   func(s *xproto.SetupInfo, _ *xproto.ScreenInfo) { s.ImageByteOrder = xproto.ImageOrderMSBFirst },
		"16 bits":      func(s *xproto.SetupInfo, _ *xproto.ScreenInfo) { s.PixmapFormats[0].BitsPerPixel = 16 },
		"swapped reds": func(_ *xproto.SetupInfo, c *xproto.ScreenInfo) { c.AllowedDepths[0].Visuals[0].RedMask = 0xff },
		"no visual":    func(_ *xproto.SetupInfo, c *xproto.ScreenInfo) { c.RootVisual = 9 },
	} {
		s, c := good()
		bend(s, c)
		if checkLayout(s, c) == nil {
			t.Errorf("%s was read", name)
		}
	}
}
