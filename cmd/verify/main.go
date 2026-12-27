// Command verify is the delivery gate for mix-cut films.
//
// Why Go, not the old Python script: verification runs on every delivery,
// often inside batch/CI jobs on machines without a Python venv. A single
// static binary with no interpreter dependency, typed probe parsing, and
// concurrent segment-volume checks replaces scripts/verify_video.py
// (kept for reference; it only counted frames and checked decode).
//
// Checks, each learned from a real failure (see README error log):
//   - frame count actually counted, not metadata (E3 class)
//   - full decode, zero errors
//   - per-segment volume: every 3s window must have sound (E11: the
//     "second half silent" report was a 62.5MB / 12.8Mbps file whose
//     phone-preview stream could not keep up; segment RMS was fine,
//     so bitrate is checked too)
//   - bitrate ceiling warning for phone preview
//   - faststart: moov box before mdat
//
// Usage: verify [-json] [-seg 3] film.mp4
// Exit: 0 pass, 1 fail, 2 usage/tool error.
package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type Probe struct {
	Streams []struct {
		CodecName    string `json:"codec_name"`
		CodecType    string `json:"codec_type"`
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		NbReadFrames string `json:"nb_read_frames"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
		Size     string `json:"size"`
		BitRate  string `json:"bit_rate"`
	} `json:"format"`
}

type Segment struct {
	StartSec float64 `json:"start_sec"`
	MeanDB   float64 `json:"mean_db"`
	MaxDB    float64 `json:"max_db"`
	Silent   bool    `json:"silent"`
}

// MarshalJSON emits null for non-finite dB values: a fully silent
// segment measures -inf, which encoding/json rejects outright, so
// -json used to print nothing (the encode error was swallowed) for
// exactly the films that fail the silence check.
func (s Segment) MarshalJSON() ([]byte, error) {
	finite := func(v float64) *float64 {
		if math.IsInf(v, 0) || math.IsNaN(v) {
			return nil
		}
		return &v
	}
	type segmentJSON struct {
		StartSec float64  `json:"start_sec"`
		MeanDB   *float64 `json:"mean_db"`
		MaxDB    *float64 `json:"max_db"`
		Silent   bool     `json:"silent"`
	}
	return json.Marshal(segmentJSON{s.StartSec, finite(s.MeanDB), finite(s.MaxDB), s.Silent})
}

type Report struct {
	File        string    `json:"file"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	Frames      int64     `json:"frames_counted"`
	DurationSec float64   `json:"duration_sec"`
	SizeMB      float64   `json:"size_mb"`
	BitrateMbps float64   `json:"bitrate_mbps"`
	HasAudio    bool      `json:"has_audio"`
	Faststart   bool      `json:"faststart_moov_before_mdat"`
	DecodeOK    bool      `json:"decode_ok"`
	Segments    []Segment `json:"segments"`
	Warnings    []string  `json:"warnings,omitempty"`
	Failures    []string  `json:"failures,omitempty"`
	Pass        bool      `json:"pass"`
}

const (
	// Segment length bounds: -seg 0/negative/NaN used to reach
	// make([]Segment, ceil(duration/seg)) and panic (or try to
	// allocate an absurd slice for a tiny seg on a long film).
	// 0.1s is already far finer than the 3s default; 3600s caps
	// the other end. Total segments are capped too, so a bogus
	// duration from probe metadata cannot allocate unboundedly.
	minSegSec   = 0.1
	maxSegSec   = 3600.0
	maxSegments = 10000
	// Phone preview streams the file; above ~10 Mbps a 30-40s film
	// stalls and drops audio mid-playback (E11, measured 12.8 Mbps).
	bitrateWarnMbps = 10.0
	// A segment is silent when even its peak is inaudible.
	silentMaxDB = -40.0
)

func probe(path string) (*Probe, error) {
	out, err := exec.Command("ffprobe", "-v", "error", "-count_frames",
		"-show_entries", "stream=codec_name,codec_type,width,height,nb_read_frames",
		"-show_entries", "format=duration,size,bit_rate",
		"-of", "json", path).Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe: %w", err)
	}
	var p Probe
	if err := json.Unmarshal(out, &p); err != nil {
		return nil, fmt.Errorf("parse ffprobe json: %w", err)
	}
	return &p, nil
}

// tailBuffer keeps only the last limit bytes written to it while
// counting the total. ffmpeg stderr was buffered without bound:
// a corrupt long film can spew decode errors for its whole runtime,
// so the gate's memory grew with the damage it was checking. The
// tail (not the head) is kept because volumedetect prints its
// mean/max lines at the very end of segmentVolume's stderr; a head
// cap would lose them and misreport loud segments as silent.
// Write always consumes all of p so ffmpeg never blocks or dies
// on SIGPIPE just because the cap was reached.
type tailBuffer struct {
	limit int
	buf   []byte
	total int64
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.total += int64(len(p))
	if len(p) >= t.limit {
		t.buf = append(t.buf[:0], p[len(p)-t.limit:]...)
		return len(p), nil
	}
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.limit {
		t.buf = append(t.buf[:0], t.buf[len(t.buf)-t.limit:]...)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string { return string(t.buf) }

const stderrTailBytes = 64 << 10

func decodeOK(path string) bool {
	cmd := exec.Command("ffmpeg", "-v", "error", "-i", path, "-f", "null", "-")
	stderr := &tailBuffer{limit: stderrTailBytes}
	cmd.Stderr = stderr
	return cmd.Run() == nil && stderr.total == 0
}

var (
	meanRe = regexp.MustCompile(`mean_volume:\s*(-?\d+(?:\.\d+)?|-inf) dB`)
	maxRe  = regexp.MustCompile(`max_volume:\s*(-?\d+(?:\.\d+)?|-inf) dB`)
)

func parseVolume(stderr string) (mean, max float64, ok bool) {
	// Take the LAST match, not the first: ffmpeg echoes the input
	// path near the top of stderr, so a film literally named
	// "mean_volume: -1.0 dB max_volume: -1.0 dB.mp4" used to supply
	// its own loud readings and mask a silent segment. The real
	// volumedetect lines print at the very end.
	last := func(re *regexp.Regexp) []string {
		all := re.FindAllStringSubmatch(stderr, -1)
		if len(all) == 0 {
			return nil
		}
		return all[len(all)-1]
	}
	m := last(meanRe)
	x := last(maxRe)
	if m == nil || x == nil {
		return 0, 0, false
	}
	parse := func(s string) (float64, bool) {
		if s == "-inf" {
			return math.Inf(-1), true
		}
		v, err := strconv.ParseFloat(s, 64)
		return v, err == nil
	}
	mean, okMean := parse(m[1])
	max, okMax := parse(x[1])
	if !okMean || !okMax {
		return 0, 0, false
	}
	return mean, max, true
}

func segmentVolume(path string, start, dur float64) Segment {
	cmd := exec.Command("ffmpeg", "-v", "info",
		"-ss", strconv.FormatFloat(start, 'f', 3, 64),
		"-t", strconv.FormatFloat(dur, 'f', 3, 64),
		"-i", path, "-map", "0:a:0", "-af", "volumedetect", "-f", "null", "-")
	stderr := &tailBuffer{limit: stderrTailBytes}
	cmd.Stderr = stderr
	_ = cmd.Run()
	mean, max, ok := parseVolume(stderr.String())
	if !ok {
		return Segment{StartSec: start, MeanDB: math.Inf(-1), MaxDB: math.Inf(-1), Silent: true}
	}
	return Segment{StartSec: start, MeanDB: mean, MaxDB: max, Silent: max < silentMaxDB}
}

// moovBeforeMdat walks top-level MP4 boxes; faststart means the moov
// index sits before the media data so preview can start immediately.
func moovBeforeMdat(r io.ReaderAt, size int64) bool {
	var off int64
	hdr := make([]byte, 16)
	for off+8 <= size {
		if _, err := r.ReadAt(hdr[:8], off); err != nil {
			return false
		}
		boxSize := int64(binary.BigEndian.Uint32(hdr[:4]))
		boxType := string(hdr[4:8])
		headerLen := int64(8)
		if boxSize == 1 { // 64-bit largesize: header is 16 bytes
			if _, err := r.ReadAt(hdr[8:16], off+8); err != nil {
				return false
			}
			boxSize = int64(binary.BigEndian.Uint64(hdr[8:16]))
			headerLen = 16
		}
		if boxSize == 0 { // extends to EOF: no box can follow it
			return boxType == "moov"
		}
		// Validate bounds before trusting the type: a largesize
		// smaller than its own 16-byte header (e.g. 12) used to land
		// the walk mid-header, where crafted payload bytes spelling
		// "moov" faked faststart on a file whose real mdat came
		// first; a box claiming bytes past EOF is truncated, so a
		// "moov" header inside it proves nothing either.
		if boxSize < headerLen || boxSize > size-off {
			return false
		}
		if boxType == "moov" {
			return true
		}
		if boxType == "mdat" {
			return false
		}
		off += boxSize
	}
	return false
}

// segmentCount validates segSec and returns how many volume
// segments a film of durationSec needs, or an error for a seg
// outside [minSegSec, maxSegSec] / a count past maxSegments.
func segmentCount(durationSec, segSec float64) (int, error) {
	if math.IsNaN(segSec) || math.IsInf(segSec, 0) || segSec < minSegSec || segSec > maxSegSec {
		return 0, fmt.Errorf("invalid -seg %v: want %v..%v seconds", segSec, minSegSec, maxSegSec)
	}
	if durationSec <= 0 || math.IsNaN(durationSec) || math.IsInf(durationSec, 0) {
		return 0, nil
	}
	n := math.Ceil(durationSec / segSec)
	if n > maxSegments {
		return 0, fmt.Errorf("too many segments: %.0fs at %vs each exceeds %d; use a larger -seg", durationSec, segSec, maxSegments)
	}
	return int(n), nil
}

// parseFinite parses a probe numeric field, returning 0 for anything
// unparseable or non-finite: ParseFloat accepts "NaN"/"+Inf", and an
// Inf size/bitrate used to flow into the report, where -json encode
// then failed outright instead of printing the verdict.
func parseFinite(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func verify(path string, segSec float64) (*Report, error) {
	if _, err := segmentCount(0, segSec); err != nil {
		return nil, err
	}
	p, err := probe(path)
	if err != nil {
		return nil, err
	}
	rep := &Report{File: path}
	rep.DurationSec = parseFinite(p.Format.Duration)
	sizeBytes := parseFinite(p.Format.Size)
	rep.SizeMB = sizeBytes / 1e6
	if br := parseFinite(p.Format.BitRate); br > 0 {
		rep.BitrateMbps = br / 1e6
	} else if rep.DurationSec > 0 {
		rep.BitrateMbps = sizeBytes * 8 / rep.DurationSec / 1e6
	}
	for _, s := range p.Streams {
		if s.CodecType == "video" && rep.Width == 0 {
			rep.Width, rep.Height = s.Width, s.Height
			rep.Frames, _ = strconv.ParseInt(s.NbReadFrames, 10, 64)
		}
		if s.CodecType == "audio" {
			rep.HasAudio = true
		}
	}
	if f, err := os.Open(path); err == nil {
		if st, err := f.Stat(); err == nil {
			rep.Faststart = moovBeforeMdat(f, st.Size())
		}
		f.Close()
	}
	rep.DecodeOK = decodeOK(path)

	if rep.HasAudio && rep.DurationSec > 0 {
		n, err := segmentCount(rep.DurationSec, segSec)
		if err != nil {
			return nil, err
		}
		rep.Segments = make([]Segment, n)
		var wg sync.WaitGroup
		sem := make(chan struct{}, 4)
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				start := float64(i) * segSec
				rep.Segments[i] = segmentVolume(path, start, math.Min(segSec, rep.DurationSec-start))
			}(i)
		}
		wg.Wait()
	}
	judge(rep)
	return rep, nil
}

func judge(rep *Report) {
	if rep.Frames <= 0 {
		rep.Failures = append(rep.Failures, "no frames counted")
	}
	if rep.Width <= 0 || rep.Height <= 0 {
		rep.Failures = append(rep.Failures, "no video dimensions probed")
	}
	// A missing/unparseable duration parses to 0, which also skips
	// the segment-volume scan in verify(); without this failure a
	// film whose silence was never checked could still PASS.
	if rep.DurationSec <= 0 || math.IsNaN(rep.DurationSec) || math.IsInf(rep.DurationSec, 0) {
		rep.Failures = append(rep.Failures, "no duration probed, segment volume unchecked")
	}
	if math.IsNaN(rep.SizeMB) || math.IsInf(rep.SizeMB, 0) || rep.SizeMB < 0 ||
		math.IsNaN(rep.BitrateMbps) || math.IsInf(rep.BitrateMbps, 0) || rep.BitrateMbps < 0 {
		rep.Failures = append(rep.Failures, "size/bitrate not probed")
	}
	if !rep.DecodeOK {
		rep.Failures = append(rep.Failures, "decode errors")
	}
	if !rep.HasAudio {
		rep.Failures = append(rep.Failures, "no audio stream")
	}
	for _, s := range rep.Segments {
		if s.Silent {
			rep.Failures = append(rep.Failures,
				fmt.Sprintf("silent segment at %.0fs (max %.1f dB)", s.StartSec, s.MaxDB))
		}
	}
	if !rep.Faststart {
		rep.Warnings = append(rep.Warnings, "not faststart: moov after mdat, preview starts slow")
	}
	if rep.BitrateMbps > bitrateWarnMbps {
		rep.Warnings = append(rep.Warnings,
			fmt.Sprintf("bitrate %.1f Mbps > %.0f: phone preview may stall/drop audio (E11), re-encode CRF21-22",
				rep.BitrateMbps, bitrateWarnMbps))
	}
	rep.Pass = len(rep.Failures) == 0
}

func main() {
	asJSON := flag.Bool("json", false, "emit JSON report")
	seg := flag.Float64("seg", 3, "volume segment length in seconds")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: verify [-json] [-seg 3] film.mp4")
		os.Exit(2)
	}
	rep, err := verify(flag.Arg(0), *seg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(os.Stderr, "encode report:", err)
			os.Exit(2)
		}
	} else {
		fmt.Printf("%s\n  %dx%d  %d frames counted  %.2fs  %.1fMB  %.1f Mbps\n",
			rep.File, rep.Width, rep.Height, rep.Frames, rep.DurationSec, rep.SizeMB, rep.BitrateMbps)
		fmt.Printf("  decode=%v faststart=%v audio=%v\n", rep.DecodeOK, rep.Faststart, rep.HasAudio)
		parts := make([]string, len(rep.Segments))
		for i, s := range rep.Segments {
			parts[i] = fmt.Sprintf("%.0fs:%.1f", s.StartSec, s.MeanDB)
		}
		fmt.Printf("  segment mean dB: %s\n", strings.Join(parts, " "))
		for _, w := range rep.Warnings {
			fmt.Printf("  WARN %s\n", w)
		}
		for _, f := range rep.Failures {
			fmt.Printf("  FAIL %s\n", f)
		}
		if rep.Pass {
			fmt.Println("  PASS")
		} else {
			fmt.Println("  FAIL")
		}
	}
	if !rep.Pass {
		os.Exit(1)
	}
}
