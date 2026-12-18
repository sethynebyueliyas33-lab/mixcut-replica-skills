// audio-check: WAV 音量门禁。混剪成片抽音轨成 WAV 后判定有没有声、
// 静音占比、削波占比。退出码 0 通过 / 1 不通过 / 2 用法或解析错误。
package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
)

type report struct {
	File         string   `json:"file"`
	OK           bool     `json:"ok"`
	DurationS    float64  `json:"duration_s"`
	SampleRate   int      `json:"sample_rate"`
	Channels     int      `json:"channels"`
	PeakDBFS     float64  `json:"peak_dbfs"`
	RMSDBFS      float64  `json:"rms_dbfs"`
	SilenceRatio float64  `json:"silence_ratio"`
	ClipRatio    float64  `json:"clip_ratio"`
	Reasons      []string `json:"reasons"`
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("audio-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	minPeak := fs.Float64("min-peak", -20, "peak dBFS lower bound")
	minRMS := fs.Float64("min-rms", -40, "RMS dBFS lower bound")
	maxSilence := fs.Float64("max-silence", 0.95, "silence sample ratio upper bound")
	maxClip := fs.Float64("max-clip", 0.01, "clipped sample ratio upper bound")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: audio-check [flags] file.wav")
		return 2
	}
	// NaN 阈值会让所有比较为假、门禁静默放行；占比阈值须在 [0,1]。
	for _, f := range []struct {
		name string
		v    float64
	}{{"min-peak", *minPeak}, {"min-rms", *minRMS}, {"max-silence", *maxSilence}, {"max-clip", *maxClip}} {
		if math.IsNaN(f.v) || math.IsInf(f.v, 0) {
			fmt.Fprintf(stderr, "flag -%s must be finite, got %v\n", f.name, f.v)
			return 2
		}
	}
	if *maxSilence < 0 || *maxSilence > 1 || *maxClip < 0 || *maxClip > 1 {
		fmt.Fprintln(stderr, "flags -max-silence and -max-clip must be in [0,1]")
		return 2
	}
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	rep, err := analyze(fs.Arg(0), data)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	rep.Reasons = []string{}
	if rep.PeakDBFS < *minPeak {
		rep.Reasons = append(rep.Reasons, fmt.Sprintf("peak %.1f dBFS < %.1f", rep.PeakDBFS, *minPeak))
	}
	if rep.RMSDBFS < *minRMS {
		rep.Reasons = append(rep.Reasons, fmt.Sprintf("rms %.1f dBFS < %.1f", rep.RMSDBFS, *minRMS))
	}
	if rep.SilenceRatio > *maxSilence {
		rep.Reasons = append(rep.Reasons, fmt.Sprintf("silence ratio %.3f > %.3f", rep.SilenceRatio, *maxSilence))
	}
	if rep.ClipRatio > *maxClip {
		rep.Reasons = append(rep.Reasons, fmt.Sprintf("clip ratio %.3f > %.3f", rep.ClipRatio, *maxClip))
	}
	rep.OK = len(rep.Reasons) == 0
	enc := json.NewEncoder(stdout)
	if err := enc.Encode(rep); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if rep.OK {
		return 0
	}
	return 1
}

func analyze(name string, b []byte) (report, error) {
	var rep report
	rep.File = name
	if len(b) < 44 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return rep, fmt.Errorf("not a RIFF/WAVE file")
	}
	var format, channels, rate, bits int
	var pcm []byte
	for off := 12; off+8 <= len(b); {
		id := string(b[off : off+4])
		size := int(binary.LittleEndian.Uint32(b[off+4 : off+8]))
		body := off + 8
		if size < 0 || body+size > len(b) {
			return rep, fmt.Errorf("truncated chunk %q", id)
		}
		switch id {
		case "fmt ":
			if size < 16 {
				return rep, fmt.Errorf("fmt chunk too small")
			}
			format = int(binary.LittleEndian.Uint16(b[body:]))
			channels = int(binary.LittleEndian.Uint16(b[body+2:]))
			rate = int(binary.LittleEndian.Uint32(b[body+4:]))
			bits = int(binary.LittleEndian.Uint16(b[body+14:]))
		case "data":
			pcm = b[body : body+size]
		}
		off = body + size
		if size%2 == 1 {
			off++
		}
	}
	if channels <= 0 || rate <= 0 || pcm == nil {
		return rep, fmt.Errorf("missing fmt or data chunk")
	}
	var samples []float64
	switch {
	case format == 1 && bits == 16:
		for i := 0; i+1 < len(pcm); i += 2 {
			samples = append(samples, float64(int16(binary.LittleEndian.Uint16(pcm[i:])))/32768)
		}
	case format == 3 && bits == 32:
		for i := 0; i+3 < len(pcm); i += 4 {
			v := float64(math.Float32frombits(binary.LittleEndian.Uint32(pcm[i:])))
			// NaN/Inf 采样会污染 peak/RMS：比较全为假、JSON 编码失败，
			// 曾导致混入 NaN 的响亮音频退出码 0 且无输出。直接判解析错误。
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return rep, fmt.Errorf("non-finite float32 sample at index %d", i/4)
			}
			samples = append(samples, v)
		}
	default:
		return rep, fmt.Errorf("unsupported WAV format %d bits %d (want PCM16 or float32)", format, bits)
	}
	if len(samples) == 0 {
		return rep, fmt.Errorf("no samples")
	}
	var peak, sumSq float64
	var silent, clipped int
	for _, s := range samples {
		a := math.Abs(s)
		if a > peak {
			peak = a
		}
		sumSq += s * s
		if a < 0.00316 { // -50 dBFS
			silent++
		}
		if a >= 0.999 {
			clipped++
		}
	}
	n := float64(len(samples))
	rep.SampleRate = rate
	rep.Channels = channels
	rep.DurationS = round3(n / float64(channels) / float64(rate))
	rep.PeakDBFS = dbfs(peak)
	rep.RMSDBFS = dbfs(math.Sqrt(sumSq / n))
	rep.SilenceRatio = round3(float64(silent) / n)
	rep.ClipRatio = round3(float64(clipped) / n)
	return rep, nil
}

func dbfs(v float64) float64 {
	if v <= 0 {
		return -999
	}
	return math.Round(20*math.Log10(v)*10) / 10
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
