// Command clip converts a part of a video to the clips that package ui plays.
// It needs ffmpeg, and writes the clips to stdout.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/MacroPower/macropower.github.io/ssh/clip"
)

// The sizes of the clips in cells, from the largest. They have the aspect
// ratio of 4 to 3, because a cell is twice as high as it is wide.
var sizes = [...]struct{ cols, rows int }{{96, 36}, {64, 24}}

func main() {
	err := run(context.Background(), os.Args[1:], os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "clip: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, w io.Writer) error {
	flags := flag.NewFlagSet("clip", flag.ContinueOnError)
	start := flags.Duration("start", 0, "where the clip starts in the video")
	length := flags.Duration("length", 17*time.Second, "how long the clip is")
	fps := flags.Int("fps", 12, "frames per second")

	err := flags.Parse(args)
	if err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	if flags.NArg() != 1 {
		return errors.New("usage: clip [flags] video")
	}

	clips := make([]*clip.Clip, len(sizes))
	for i, s := range sizes {
		images, err := decode(ctx, flags.Arg(0), *start, *length, *fps, s.cols, 2*s.rows)
		if err != nil {
			return err
		}

		clips[i], err = clip.New(s.cols, s.rows, *fps, images)
		if err != nil {
			return fmt.Errorf("make a clip of %d by %d: %w", s.cols, s.rows, err)
		}
	}

	out := bufio.NewWriter(w)

	err = clip.Write(out, clips)
	if err != nil {
		return err
	}

	err = out.Flush()
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

// decode returns the frames of the middle of the video, which it crops to the
// aspect ratio of w to h. It removes noise, because noise changes cells.
func decode(ctx context.Context, video string, start, length time.Duration, fps, w, h int) ([]*image.RGBA, error) {
	seconds := func(d time.Duration) string { return strconv.FormatFloat(d.Seconds(), 'f', 3, 64) }

	filter := "hqdn3d=6:4:12:9," +
		fmt.Sprintf("crop='min(iw,ih*%[1]d/%[2]d)':'min(ih,iw*%[2]d/%[1]d)',", w, h) +
		fmt.Sprintf("fps=%d,scale=%d:%d:flags=area", fps, w, h)

	//nolint:gosec // The arguments are from the person who runs the command.
	cmd := exec.CommandContext(
		ctx,
		"ffmpeg",
		"-v",
		"error",
		"-ss",
		seconds(start),
		"-t",
		seconds(length),
		"-i",
		video,
		"-vf",
		filter,
		"-f",
		"rawvideo",
		"-pix_fmt",
		"rgba",
		"-",
	)
	cmd.Stderr = os.Stderr

	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("run ffmpeg: %w", err)
	}

	var images []*image.RGBA

	for n := 4 * w * h; len(raw) >= n; raw = raw[n:] {
		images = append(images, &image.RGBA{Pix: raw[:n:n], Stride: 4 * w, Rect: image.Rect(0, 0, w, h)})
	}

	return images, nil
}
