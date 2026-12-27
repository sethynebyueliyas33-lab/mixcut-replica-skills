package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestParseVolume(t *testing.T) {
	stderr := "[Parsed_volumedetect_0 @ 0x1] mean_volume: -12.4 dB\n" +
		"[Parsed_volumedetect_0 @ 0x1] max_volume: -1.2 dB\n"
	mean, max, ok := parseVolume(stderr)
	if !ok || mean != -12.4 || max != -1.2 {
		t.Fatalf("got %v %v %v", mean, max, ok)
	}
	mean, max, ok = parseVolume("mean_volume: -inf dB\nmax_volume: -inf dB\n")
	if !ok || !math.IsInf(mean, -1) || !math.IsInf(max, -1) {
		t.Fatalf("silent parse: %v %v %v", mean, max, ok)
	}
	if _, _, ok = parseVolume("no volume here"); ok {
		t.Fatal("expected not ok")
	}
	// ffmpeg echoes the input path first: a filename carrying fake
	// loud readings must not mask the real (silent) volumedetect
	// lines at the end of stderr.
	spoofed := "Input #0, mov, from 'mean_volume: -1.0 dB max_volume: -1.0 dB.mp4':\n" +
		"[Parsed_volumedetect_0 @ 0x1] mean_volume: -inf dB\n" +
		"[Parsed_volumedetect_0 @ 0x1] max_volume: -inf dB\n"
	mean, max, ok = parseVolume(spoofed)
	if !ok || !math.IsInf(mean, -1) || !math.IsInf(max, -1) {
		t.Fatalf("filename spoof masked silence: %v %v %v", mean, max, ok)
	}
	// Malformed numbers are not readings (the old [\d.]+ pattern
	// matched ".." and ParseFloat's ignored error turned it into
	// 0 dB, i.e. loud).
	if _, _, ok = parseVolume("mean_volume: -.. dB\nmax_volume: -1.2.3 dB\n"); ok {
		t.Fatal("malformed volume numbers must not parse as 0 dB")
	}
}

func box(typ string, payload int) []byte {
	b := make([]byte, 8+payload)
	binary.BigEndian.PutUint32(b[:4], uint32(8+payload))
	copy(b[4:8], typ)
	return b
}

func TestMoovBeforeMdat(t *testing.T) {
	fast := append(append(box("ftyp", 8), box("moov", 16)...), box("mdat", 100)...)
	if !moovBeforeMdat(bytes.NewReader(fast), int64(len(fast))) {
		t.Fatal("faststart file not detected")
	}
	slow := append(append(box("ftyp", 8), box("mdat", 100)...), box("moov", 16)...)
	if moovBeforeMdat(bytes.NewReader(slow), int64(len(slow))) {
		t.Fatal("non-faststart file misdetected")
	}
	// A largesize smaller than its 16-byte header must not let the
	// walk land mid-header and read payload bytes as a moov box.
	fake := make([]byte, 0, 32)
	hdr := make([]byte, 16)
	binary.BigEndian.PutUint32(hdr[:4], 1)
	copy(hdr[4:8], "free")
	binary.BigEndian.PutUint64(hdr[8:16], 12)
	fake = append(fake, hdr...)
	fake = append(fake, []byte("moov")...)
	fake = append(fake, box("mdat", 8)...)
	if moovBeforeMdat(bytes.NewReader(fake), int64(len(fake))) {
		t.Fatal("crafted largesize<16 faked faststart")
	}
	// A moov box claiming bytes past EOF is truncated, not faststart.
	trunc := box("moov", 16)
	binary.BigEndian.PutUint32(trunc[:4], 4096)
	if moovBeforeMdat(bytes.NewReader(trunc), int64(len(trunc))) {
		t.Fatal("truncated moov misdetected as faststart")
	}
	// A valid largesize box before moov still detects faststart.
	large := make([]byte, 16+8)
	binary.BigEndian.PutUint32(large[:4], 1)
	copy(large[4:8], "free")
	binary.BigEndian.PutUint64(large[8:16], uint64(len(large)))
	large = append(large, box("moov", 16)...)
	large = append(large, box("mdat", 8)...)
	if !moovBeforeMdat(bytes.NewReader(large), int64(len(large))) {
		t.Fatal("valid largesize box before moov not detected")
	}
}

func TestJudge(t *testing.T) {
	rep := &Report{Width: 1080, Height: 1350, Frames: 100, DurationSec: 24,
		DecodeOK: true, HasAudio: true, Faststart: true,
		BitrateMbps: 12.8,
		Segments:    []Segment{{StartSec: 0, MeanDB: -12, MaxDB: -1}}}
	judge(rep)
	if !rep.Pass || len(rep.Warnings) != 1 {
		t.Fatalf("E11 bitrate should warn, not fail: %+v", rep)
	}
	rep.Segments = append(rep.Segments, Segment{StartSec: 21, Silent: true, MaxDB: -60})
	judge(rep)
	if rep.Pass {
		t.Fatal("silent segment must fail")
	}
	// Missing dimensions/duration (unparseable probe metadata) must
	// fail: duration 0 also skips the segment-volume scan, so a
	// PASS here would mean silence was never checked.
	for _, bad := range []*Report{
		{Height: 1350, Frames: 100, DurationSec: 24, DecodeOK: true, HasAudio: true, Faststart: true},
		{Width: 1080, Frames: 100, DurationSec: 24, DecodeOK: true, HasAudio: true, Faststart: true},
		{Width: 1080, Height: 1350, Frames: 100, DecodeOK: true, HasAudio: true, Faststart: true},
		{Width: 1080, Height: 1350, Frames: 100, DurationSec: math.NaN(), DecodeOK: true, HasAudio: true, Faststart: true},
		// Negative frame count (crafted nb_read_frames) is no frames.
		{Width: 1080, Height: 1350, Frames: -5, DurationSec: 24, DecodeOK: true, HasAudio: true, Faststart: true},
		// Non-finite size/bitrate must fail, not break -json encode.
		{Width: 1080, Height: 1350, Frames: 100, DurationSec: 24, SizeMB: math.Inf(1), DecodeOK: true, HasAudio: true, Faststart: true},
		{Width: 1080, Height: 1350, Frames: 100, DurationSec: 24, BitrateMbps: math.NaN(), DecodeOK: true, HasAudio: true, Faststart: true},
	} {
		judge(bad)
		if bad.Pass || len(bad.Failures) == 0 {
			t.Fatalf("incomplete probe must fail: %+v", bad)
		}
	}
}

func TestSegmentCount(t *testing.T) {
	if n, err := segmentCount(30, 3); err != nil || n != 10 {
		t.Fatalf("30s/3s: got %d, %v", n, err)
	}
	if n, err := segmentCount(0, 3); err != nil || n != 0 {
		t.Fatalf("no duration: got %d, %v", n, err)
	}
	for _, seg := range []float64{0, -1, 0.01, 3601, math.NaN(), math.Inf(1)} {
		if _, err := segmentCount(30, seg); err == nil {
			t.Fatalf("seg %v must be rejected, not panic in make()", seg)
		}
	}
	if _, err := segmentCount(1e9, 0.1); err == nil {
		t.Fatal("absurd duration/seg must hit the segment cap")
	}
}

func TestReportJSONSilentSegment(t *testing.T) {
	// -inf dB (fully silent) must not break -json output.
	rep := &Report{Segments: []Segment{
		{StartSec: 0, MeanDB: math.Inf(-1), MaxDB: math.Inf(-1), Silent: true},
		{StartSec: 3, MeanDB: -12.4, MaxDB: -1.2},
	}}
	out, err := json.Marshal(rep)
	if err != nil {
		t.Fatalf("marshal silent report: %v", err)
	}
	if !strings.Contains(string(out), `"mean_db":null`) ||
		!strings.Contains(string(out), `"mean_db":-12.4`) {
		t.Fatalf("unexpected json: %s", out)
	}
}

func TestTailBufferKeepsTailAndCountsTotal(t *testing.T) {
	tb := &tailBuffer{limit: 8}
	// Chunked writes past the cap: only the last 8 bytes survive,
	// which is where volumedetect's mean/max lines land.
	for _, chunk := range []string{"0123456789", "abcdef", "XYZ"} {
		n, err := tb.Write([]byte(chunk))
		if err != nil || n != len(chunk) {
			t.Fatalf("Write(%q) = %d, %v; want full consume", chunk, n, err)
		}
	}
	if got := tb.String(); got != "bcdefXYZ" {
		t.Fatalf("tail = %q, want %q", got, "bcdefXYZ")
	}
	if tb.total != 19 {
		t.Fatalf("total = %d, want 19", tb.total)
	}
	// One write larger than the cap keeps its own tail.
	tb2 := &tailBuffer{limit: 4}
	if _, err := tb2.Write([]byte("mean_volume: -12.4 dB")); err != nil {
		t.Fatal(err)
	}
	if got := tb2.String(); got != "4 dB" || tb2.total != 21 {
		t.Fatalf("oversize write: tail %q total %d", got, tb2.total)
	}
	// Under the cap nothing is dropped (decodeOK's empty check
	// relies on total, segmentVolume on the full text).
	tb3 := &tailBuffer{limit: stderrTailBytes}
	tb3.Write([]byte("clean"))
	if tb3.String() != "clean" || tb3.total != 5 {
		t.Fatalf("under cap: %q total %d", tb3.String(), tb3.total)
	}
}

func TestParseFinite(t *testing.T) {
	for in, want := range map[string]float64{
		"24.5": 24.5, "0": 0, "": 0, "abc": 0,
		"NaN": 0, "+Inf": 0, "-Inf": 0, "1e999": 0,
	} {
		if got := parseFinite(in); got != want {
			t.Fatalf("parseFinite(%q) = %v, want %v", in, got, want)
		}
	}
}
