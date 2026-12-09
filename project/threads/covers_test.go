package threads

import (
	"bytes"
	"context"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestCoverBlobNamesAThreadsCover(t *testing.T) {
	t.Parallel()
	if got, want := coverBlob("th_1"), "cover-th_1"; got != want {
		t.Fatalf("coverBlob = %q, want %q", got, want)
	}
}

// There is no store behind these covers: a frame that reached it would panic.
func TestKeepIgnoresAnEmptyOrOversizedStill(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		jpeg []byte
	}{
		{"no bytes", nil},
		{"empty", []byte{}},
		{"over 2 MB", bytes.Repeat([]byte{0xff}, 2<<20+1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := NewCovers(nil, nil, quietLogger())
			s.Keep(context.Background(), &pb.ScreenFrame{Run: "r_1", Jpeg: c.jpeg})
			if len(s.m) != 0 {
				t.Fatalf("kept %d covers", len(s.m))
			}
		})
	}
}
