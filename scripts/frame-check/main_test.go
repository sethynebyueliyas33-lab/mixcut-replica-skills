package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

var (
	colColor = color.RGBA{120, 90, 60, 255}
	colBlack = color.RGBA{0, 0, 0, 255}
	colWhite = color.RGBA{255, 255, 255, 255}
)

func fill(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func base(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fill(img, 0, 0, w, h, colColor)
	return img
}

func TestNormalFrameOK(t *testing.T) {
	res := analyze(base(200, 200))
	if !res.OK || res.BorderTop != 0 || res.BorderBottom != 0 || res.BlackRatio != 0 {
		t.Fatalf("normal frame should pass: %+v", res)
	}
}

func TestLetterboxFails(t *testing.T) {
	img := base(200, 200)
	fill(img, 0, 0, 200, 20, colBlack)    // top 10%
	fill(img, 0, 180, 200, 200, colBlack) // bottom 10%
	res := analyze(img)
	if res.OK || res.BorderTop != 0.1 || res.BorderBottom != 0.1 {
		t.Fatalf("letterbox should fail with 0.1 borders: %+v", res)
	}
}

func TestPillarboxFails(t *testing.T) {
	img := base(200, 200)
	fill(img, 0, 0, 16, 200, colBlack)    // left 8%
	fill(img, 184, 0, 200, 200, colBlack) // right 8%
	res := analyze(img)
	if res.OK || res.BorderLeft != 0.08 || res.BorderRight != 0.08 {
		t.Fatalf("pillarbox should fail with 0.08 borders: %+v", res)
	}
}

func TestPureBlackFails(t *testing.T) {
	img := base(200, 200)
	fill(img, 0, 0, 200, 200, colBlack)
	res := analyze(img)
	if res.OK || res.BlackRatio != 1 || res.MeanLuma != 0 {
		t.Fatalf("pure black should fail: %+v", res)
	}
}

func TestSubtitleBoxPasses(t *testing.T) {
	img := base(200, 200)
	fill(img, 0, 176, 200, 200, colBlack) // bottom 12% subtitle box
	// white text strokes: two text rows inside the box
	fill(img, 40, 180, 160, 184, colWhite)
	fill(img, 50, 190, 150, 194, colWhite)
	res := analyze(img)
	if !res.OK {
		t.Fatalf("subtitle box with text should pass: %+v", res)
	}
	if res.BorderBottom > 0.03 {
		t.Fatalf("subtitle padding border too large: %+v", res)
	}
}

func TestThinBarPasses(t *testing.T) {
	img := base(200, 200)
	fill(img, 0, 0, 200, 2, colBlack) // top 1%
	res := analyze(img)
	if !res.OK || res.BorderTop != 0.01 {
		t.Fatalf("thin 1%% bar should pass: %+v", res)
	}
}

func TestRunExitCodes(t *testing.T) {
	var out, errb bytes.Buffer
	if rc := run(nil, &out, &errb); rc != 2 {
		t.Fatalf("no args rc=%d want 2", rc)
	}
	if rc := run([]string{"-h"}, &out, &errb); rc != 2 {
		t.Fatalf("flag rc=%d want 2", rc)
	}
	if rc := run([]string{filepath.Join(t.TempDir(), "nope.png")}, &out, &errb); rc != 1 {
		t.Fatalf("missing file rc=%d want 1", rc)
	}
	p := filepath.Join(t.TempDir(), "frame.png")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, base(200, 200)); err != nil {
		t.Fatal(err)
	}
	f.Close()
	out.Reset()
	if rc := run([]string{p}, &out, &errb); rc != 0 {
		t.Fatalf("normal png rc=%d want 0, out=%s", rc, out.String())
	}
}
