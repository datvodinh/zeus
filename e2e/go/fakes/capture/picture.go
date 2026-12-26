package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
)

// The picture is one flat color, 10 by 6 macroblocks, so a test reads from any pixel what the computer shows.
const (
	blocksWide = 10
	blocksHigh = 6
	width      = blocksWide * 16
	height     = blocksHigh * 16
)

// bits writes H.264 syntax elements, most significant bit first.
type bits struct {
	b []byte
	n int
}

func (w *bits) u(v uint32, n int) {
	for i := n - 1; i >= 0; i-- {
		if w.n%8 == 0 {
			w.b = append(w.b, 0)
		}
		w.b[len(w.b)-1] |= byte(v>>i&1) << (7 - w.n%8)
		w.n++
	}
}

// ue is an unsigned Exp-Golomb number.
func (w *bits) ue(v uint32) {
	n := 0
	for (v+1)>>(n+1) != 0 {
		n++
	}
	w.u(0, n)
	w.u(v+1, n+1)
}

func (w *bits) align() {
	for w.n%8 != 0 {
		w.u(0, 1)
	}
}

// unit ends a NAL unit's bits and returns it with its start code, escaped so no start code appears inside.
func unit(head byte, w *bits) []byte {
	w.u(1, 1)
	w.align()
	out := []byte{0, 0, 0, 1, head}
	zeros := 0
	for _, b := range w.b {
		if zeros == 2 && b <= 3 {
			out = append(out, 3)
			zeros = 0
		}
		out = append(out, b)
		if b == 0 {
			zeros++
		} else {
			zeros = 0
		}
	}
	return out
}

// keyframe is c as one H.264 constrained baseline access unit, every macroblock's samples as they are (I_PCM), so
// the stand-in needs no encoder. idr tells two keyframes in a row apart.
func keyframe(c color.YCbCr, idr uint32) []byte {
	sps := &bits{}
	sps.u(66, 8)   // profile_idc: baseline
	sps.u(0xc0, 8) // constraint_set0 and 1
	sps.u(30, 8)   // level_idc
	sps.ue(0)      // seq_parameter_set_id
	sps.ue(0)      // log2_max_frame_num_minus4
	sps.ue(2)      // pic_order_cnt_type
	sps.ue(1)      // max_num_ref_frames
	sps.u(0, 1)
	sps.ue(blocksWide - 1)
	sps.ue(blocksHigh - 1)
	sps.u(1, 1) // frame_mbs_only_flag
	sps.u(1, 1) // direct_8x8_inference_flag
	sps.u(0, 2) // no cropping, no VUI

	pps := &bits{}
	pps.ue(0)
	pps.ue(0)
	pps.u(0, 2) // CAVLC, no bottom_field_pic_order
	pps.ue(0)   // one slice group
	pps.ue(0)
	pps.ue(0)
	pps.u(0, 3) // no weighted prediction
	pps.ue(0)
	pps.ue(0)
	pps.ue(0)
	pps.u(0, 3)

	s := &bits{}
	s.ue(0)   // first_mb_in_slice
	s.ue(7)   // slice_type: every slice is I
	s.ue(0)   // pic_parameter_set_id
	s.u(0, 4) // frame_num
	s.ue(idr % 2)
	s.u(0, 2) // dec_ref_pic_marking of an IDR
	s.ue(0)   // slice_qp_delta
	for range blocksWide * blocksHigh {
		s.ue(25) // I_PCM
		s.align()
		for range 256 {
			s.u(uint32(c.Y), 8)
		}
		for range 64 {
			s.u(uint32(c.Cb), 8)
		}
		for range 64 {
			s.u(uint32(c.Cr), 8)
		}
	}
	return bytes.Join([][]byte{unit(0x67, sps), unit(0x68, pps), unit(0x65, s)}, nil)
}

func stillOf(c color.YCbCr) []byte {
	img := image.NewYCbCr(image.Rect(0, 0, width, height), image.YCbCrSubsampleRatio420)
	for i := range img.Y {
		img.Y[i] = c.Y
	}
	for i := range img.Cb {
		img.Cb[i], img.Cr[i] = c.Cb, c.Cr
	}
	var b bytes.Buffer
	_ = jpeg.Encode(&b, img, nil)
	return b.Bytes()
}
