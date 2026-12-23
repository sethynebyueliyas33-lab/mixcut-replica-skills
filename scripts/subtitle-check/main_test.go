package main

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

var (
	gray  = color.RGBA{120, 120, 120, 255}
	black = color.RGBA{0, 0, 0, 255}
	white = color.RGBA{255, 255, 255, 255}
)

// synth 造 400x500 帧：灰画面，底部 boxTop 起 boxH 高黑框，框内 lines 条白字带。
func synth(boxTop, boxH, lines int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 400, 500))
	for y := 0; y < 500; y++ {
		for x := 0; x < 400; x++ {
			img.Set(x, y, gray)
		}
	}
	for y := boxTop; y < boxTop+boxH && y < 500; y++ {
		for x := 0; x < 400; x++ {
			img.Set(x, y, black)
		}
	}
	if lines > 0 && boxH > 10 {
		bandH := 8
		step := (boxH - 8) / lines
		for i := 0; i < lines; i++ {
			y0 := boxTop + 4 + i*step
			for y := y0; y < y0+bandH && y < boxTop+boxH; y++ {
				for x := 80; x < 320; x += 3 { // 稀疏笔画模拟字形
					img.Set(x, y, white)
				}
			}
		}
	}
	return img
}

func TestBilingualBoxPasses(t *testing.T) {
	rep := analyze(synth(420, 70, 2))
	if !rep.OK || rep.Lines != 2 {
		t.Fatalf("双行黑框应通过 lines=2, got %+v", rep)
	}
}

func TestSingleLinePasses(t *testing.T) {
	rep := analyze(synth(440, 50, 1))
	if !rep.OK || rep.Lines != 1 {
		t.Fatalf("单行黑框应通过, got %+v", rep)
	}
}

func TestNoBoxFails(t *testing.T) {
	rep := analyze(synth(500, 0, 0))
	if rep.OK || rep.Error == "" {
		t.Fatalf("无黑框应失败, got %+v", rep)
	}
}

func TestBoxTooTallFails(t *testing.T) {
	// 框高 200/500=0.40 > 0.30，遮画面
	rep := analyze(synth(300, 200, 2))
	if rep.OK {
		t.Fatalf("框太高应失败, got %+v", rep)
	}
}

func TestFloatingBoxFails(t *testing.T) {
	// 黑框 350..420、框下还有 80px 画面：是画面里的黑带，不是底部字幕框。
	// 原判定只看框顶/框高，这种浮框会放行生肉。
	rep := analyze(synth(350, 70, 2))
	if rep.OK || rep.BoxBottomGap <= maxBottomGap {
		t.Fatalf("浮框应失败, got %+v", rep)
	}
}

func TestEmptyBoxFails(t *testing.T) {
	rep := analyze(synth(420, 70, 0))
	if rep.OK {
		t.Fatalf("黑框无字应失败, got %+v", rep)
	}
}

func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.png")
	bad := filepath.Join(dir, "bad.png")
	for path, img := range map[string]*image.RGBA{good: synth(420, 70, 2), bad: synth(500, 0, 0)} {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	var out, errBuf bytes.Buffer
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("无参数应 2, got %d", code)
	}
	if code := run([]string{good}, &out, &errBuf); code != 0 {
		t.Fatalf("好帧应 0, got %d out=%s", code, out.String())
	}
	if code := run([]string{good, bad}, &out, &errBuf); code != 1 {
		t.Fatalf("混坏帧应 1, got %d", code)
	}
	if code := run([]string{filepath.Join(dir, "missing.png")}, &out, &errBuf); code != 1 {
		t.Fatalf("文件不存在应 1, got %d", code)
	}
}

func TestOversizedImageRejectedBeforeDecode(t *testing.T) {
	if err := checkDimensions(3840, 4800); err != nil {
		t.Fatalf("真实抽帧尺寸应放行: %v", err)
	}
	if err := checkDimensions(60000, 60000); err == nil {
		t.Fatal("超限尺寸应拦截")
	}
	// 只有头部、宣称 60000x60000 的 PNG：几十字节文件，真解码会分配整帧
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	chunk := func(typ string, data []byte) {
		var lenb [4]byte
		binary.BigEndian.PutUint32(lenb[:], uint32(len(data)))
		buf.Write(lenb[:])
		buf.WriteString(typ)
		buf.Write(data)
		crc := crc32.ChecksumIEEE(append([]byte(typ), data...))
		var crcb [4]byte
		binary.BigEndian.PutUint32(crcb[:], crc)
		buf.Write(crcb[:])
	}
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], 60000)
	binary.BigEndian.PutUint32(ihdr[4:8], 60000)
	ihdr[8], ihdr[9] = 8, 2
	chunk("IHDR", ihdr)
	chunk("IEND", nil)
	p := filepath.Join(t.TempDir(), "huge.png")
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	rep := checkFile(p)
	if rep.OK || rep.Width != 60000 || rep.Error == "" {
		t.Fatalf("伪造大图应报 too large 不解码: %+v", rep)
	}
	var out, errBuf bytes.Buffer
	if code := run([]string{"-h"}, &out, &errBuf); code != 2 {
		t.Fatalf("flag 参数应 2, got %d", code)
	}
}
