// Command helper is the remote desktop's capture helper: it starts the Sunshine fork on a shared segment and writes
// its frames to stdout as shared/media records, reading control records from stdin. The daemon starts it; -report
// runs it alone and prints what the fork delivers.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"time"

	"example.com/app/worker/daemon/capture"
)

func main() {
	o := capture.Options{}
	flag.StringVar(&o.Sunshine, "sunshine", "", "the Sunshine fork's binary")
	flag.StringVar(&o.Display, "display", "", "the display to capture, in the fork's own name for it")
	codec := flag.String("codec", "h264", "h264 or hevc")
	flag.BoolVar(&o.ForceHW, "force-hw", true, "use only a hardware encoder")
	report := flag.Duration("report", 0, "run alone this long and print what the fork delivers")
	flag.DurationVar(&o.StillEvery, "still-every", 30*time.Second, "how often to take a still while running")
	flag.Parse()
	o.Log = slog.New(slog.NewTextHandler(os.Stderr, nil))
	switch *codec {
	case "h264":
		o.Codec = capture.CodecH264
	case "hevc":
		o.Codec = capture.CodecHEVC
	default:
		fail(fmt.Errorf("codec %q: want h264 or hevc", *codec))
	}
	if o.Sunshine == "" {
		fail(errors.New("-sunshine is required"))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *report > 0 {
		fail(runReport(ctx, o, *report))
		return
	}
	fail(capture.Run(ctx, o, os.Stdout, os.Stdin))
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "helper:", err)
		os.Exit(1)
	}
}
