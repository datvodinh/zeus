package still

import (
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// The X library logs to stderr when there is no Xauthority; a daemon has no use for that line.
var _ = func() bool { xgb.Logger = log.New(io.Discard, "", 0); return true }()

// grab reads the root window of an X11 display as the server holds it, which on Wayland is only what the X11
// clients draw: the caller refuses Wayland sessions before it comes here. display is empty for $DISPLAY.
func grab(display string) (raw, error) {
	c, err := xgb.NewConnDisplay(display)
	if err != nil {
		return raw{}, fmt.Errorf("still: no X display: %w", err)
	}
	defer c.Close()
	setup := xproto.Setup(c)
	scr := setup.DefaultScreen(c)
	if err := checkLayout(setup, scr); err != nil {
		return raw{}, err
	}
	w, h := int(scr.WidthInPixels), int(scr.HeightInPixels)
	img, err := xproto.GetImage(c, xproto.ImageFormatZPixmap, xproto.Drawable(scr.Root), 0, 0, scr.WidthInPixels, scr.HeightInPixels, ^uint32(0)).Reply()
	if err != nil {
		return raw{}, fmt.Errorf("still: read the screen: %w", err)
	}
	return raw{width: w, height: h, stride: w * 4, pix: img.Data}, nil
}

// checkLayout accepts only the layout the encoder reads: 32 bits a pixel, least significant byte first, with
// red, green and blue in the usual 0xff0000, 0xff00 and 0xff, which is blue first in memory.
func checkLayout(setup *xproto.SetupInfo, scr *xproto.ScreenInfo) error {
	if setup.ImageByteOrder != xproto.ImageOrderLSBFirst {
		return errPicture
	}
	var bpp byte
	for _, f := range setup.PixmapFormats {
		if f.Depth == scr.RootDepth {
			bpp = f.BitsPerPixel
		}
	}
	if bpp != 32 {
		return errPicture
	}
	for _, d := range scr.AllowedDepths {
		for _, v := range d.Visuals {
			if v.VisualId == scr.RootVisual {
				if v.RedMask != 0xff0000 || v.GreenMask != 0xff00 || v.BlueMask != 0xff {
					return errors.Join(errPicture, errors.New("still: the screen's colours are not 8 bits each"))
				}
				return nil
			}
		}
	}
	return errPicture
}
