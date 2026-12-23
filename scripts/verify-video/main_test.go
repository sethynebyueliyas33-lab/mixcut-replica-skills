package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fake(t *testing.T, probeOut, ffmpegScript string) {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ffprobe"), []byte("#!/bin/sh\ncat <<'JSON'\n"+probeOut+"\nJSON\n"), 0o755)
	os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte("#!/bin/sh\n"+ffmpegScript+"\n"), 0o755)
	t.Setenv("FFPROBE", filepath.Join(dir, "ffprobe"))
	t.Setenv("FFMPEG", filepath.Join(dir, "ffmpeg"))
}

const goodProbe = `{"streams":[{"width":1080,"height":1920,"codec_name":"h264","nb_read_frames":"300"}],"format":{"duration":"10.5","size":"123456"}}`

func TestOK(t *testing.T) {
	fake(t, goodProbe, "exit 0")
	var out, errb bytes.Buffer
	if code := run([]string{"a.mp4"}, &out, &errb); code != 0 || !strings.Contains(out.String(), `"ok":true`) || !strings.Contains(out.String(), `"frames":300`) {
		t.Fatalf("code=%d out=%s", code, out.String())
	}
}
func TestDecodeFail(t *testing.T) {
	fake(t, goodProbe, "echo broken >&2; exit 1")
	var out, errb bytes.Buffer
	if code := run([]string{"a.mp4"}, &out, &errb); code != 1 || !strings.Contains(out.String(), `"decode_exit":1`) {
		t.Fatalf("code=%d out=%s", code, out.String())
	}
}
func TestBadJSON(t *testing.T) {
	fake(t, "not json", "exit 0")
	var out, errb bytes.Buffer
	if code := run([]string{"a.mp4"}, &out, &errb); code != 1 || !strings.Contains(out.String(), `"error"`) {
		t.Fatalf("code=%d out=%s", code, out.String())
	}
}
func TestUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 2 {
		t.Fatalf("code=%d", code)
	}
}
func TestCompare(t *testing.T) {
	fake(t, goodProbe, "exit 0")
	var out, errb bytes.Buffer
	if code := run([]string{"a.mp4", "orig.mp4"}, &out, &errb); code != 0 || !strings.Contains(out.String(), `"frames_diff":0`) {
		t.Fatalf("code=%d out=%s", code, out.String())
	}
}

func TestZeroFramesNotOK(t *testing.T) {
	zeroProbe := `{"streams":[{"width":1080,"height":1920,"codec_name":"h264","nb_read_frames":"0"}],"format":{"duration":"10.5","size":"123456"}}`
	fake(t, zeroProbe, "exit 0")
	var out, errb bytes.Buffer
	if code := run([]string{"a.mp4"}, &out, &errb); code != 1 || !strings.Contains(out.String(), `"ok":false`) || !strings.Contains(out.String(), `"frames":0`) {
		t.Fatalf("code=%d out=%s", code, out.String())
	}
}

// ffmpeg exits 0 yet prints decode errors for many corrupt films;
// that must not pass as a clean decode.
func TestDecodeErrorsWithZeroExitNotOK(t *testing.T) {
	fake(t, goodProbe, "echo 'error while decoding' >&2; exit 0")
	var out, errb bytes.Buffer
	if code := run([]string{"a.mp4"}, &out, &errb); code != 1 || !strings.Contains(out.String(), `"ok":false`) || !strings.Contains(out.String(), `"decode_exit":0`) {
		t.Fatalf("code=%d out=%s", code, out.String())
	}
}

func TestCappedBuffer(t *testing.T) {
	c := &cappedBuffer{}
	big := bytes.Repeat([]byte("x"), stderrCap*3)
	if n, err := c.Write(big); n != len(big) || err != nil {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if len(c.buf) != stderrCap || c.total != int64(len(big)) {
		t.Fatalf("buf=%d total=%d", len(c.buf), c.total)
	}
}
