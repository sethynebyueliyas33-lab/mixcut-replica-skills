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
	f, err := os.Open(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	// 流式分析：不整读文件、不展开 float64 采样数组，长音轨内存恒定。
	rep, err := analyzeAt(fs.Arg(0), f, st.Size())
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
	return analyzeAt(name, bytesReaderAt(b), int64(len(b)))
}

type bytesReaderAt []byte

func (b bytesReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 || off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// analyzeAt 两遍走文件：先扫 chunk 头定位 fmt 与 data（后出现者胜，
// 与旧整读版一致，data 在 fmt 前也认），再流式读 data 逐块统计。
// 内存恒定，不随音轨长度涨；旧版 os.ReadFile 整读再展开 []float64，
// 一小时立体声 WAV 要吃掉约 2.7GB。
func analyzeAt(name string, r io.ReaderAt, size int64) (report, error) {
	var rep report
	rep.File = name
	head := make([]byte, 12)
	if size < 44 {
		return rep, fmt.Errorf("not a RIFF/WAVE file")
	}
	if _, err := r.ReadAt(head, 0); err != nil {
		return rep, err
	}
	// RF64 is what ffmpeg writes once a WAV passes 4 GiB (long soundtrack
	// extract): "RF64" magic, 0xFFFFFFFF placeholder sizes, and the real
	// 64-bit data size in a leading ds64 chunk. Rejecting it forced a
	// re-encode/split just to check volume on exactly the longest files.
	rf64 := string(head[0:4]) == "RF64"
	if (!rf64 && string(head[0:4]) != "RIFF") || string(head[8:12]) != "WAVE" {
		return rep, fmt.Errorf("not a RIFF/WAVE file")
	}
	var ds64DataSize int64 = -1
	var format, channels, rate, bits int
	var dataOff, dataSize int64
	dataFound := false
	chunkHead := make([]byte, 8)
	for off := int64(12); off+8 <= size; {
		if _, err := r.ReadAt(chunkHead, off); err != nil {
			return rep, err
		}
		id := string(chunkHead[0:4])
		csize := int64(binary.LittleEndian.Uint32(chunkHead[4:8]))
		body := off + 8
		if rf64 && id == "data" && csize == 0xffffffff {
			if ds64DataSize < 0 {
				return rep, fmt.Errorf("RF64 data chunk without preceding ds64")
			}
			csize = ds64DataSize
		}
		if body+csize > size {
			return rep, fmt.Errorf("truncated chunk %q", id)
		}
		switch id {
		case "ds64":
			if csize < 28 {
				return rep, fmt.Errorf("ds64 chunk too small")
			}
			ds := make([]byte, 28)
			if _, err := r.ReadAt(ds, body); err != nil {
				return rep, err
			}
			ds64DataSize = int64(binary.LittleEndian.Uint64(ds[8:16]))
		case "fmt ":
			if csize < 16 {
				return rep, fmt.Errorf("fmt chunk too small")
			}
			fmtLen := csize
			if fmtLen > 40 {
				fmtLen = 40
			}
			fmtBuf := make([]byte, fmtLen)
			if _, err := r.ReadAt(fmtBuf, body); err != nil {
				return rep, err
			}
			format = int(binary.LittleEndian.Uint16(fmtBuf))
			channels = int(binary.LittleEndian.Uint16(fmtBuf[2:]))
			rate = int(binary.LittleEndian.Uint32(fmtBuf[4:]))
			bits = int(binary.LittleEndian.Uint16(fmtBuf[14:]))
			if format == 0xfffe {
				// WAVE_FORMAT_EXTENSIBLE: ffmpeg writes it for >2
				// channels; the real format tag is the first word
				// of the SubFormat GUID at offset 24, followed by
				// the fixed KSDATAFORMAT tail. Without this a 5.1
				// extract was rejected as "unsupported format".
				tail := []byte{0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}
				if csize < 40 || string(fmtBuf[28:40]) != string(tail) {
					return rep, fmt.Errorf("malformed WAVE_FORMAT_EXTENSIBLE fmt chunk")
				}
				format = int(binary.LittleEndian.Uint16(fmtBuf[24:]))
			}
		case "data":
			dataOff, dataSize, dataFound = body, csize, true
		}
		off = body + csize
		if csize%2 == 1 {
			off++
		}
	}
	if channels <= 0 || rate <= 0 || !dataFound {
		return rep, fmt.Errorf("missing fmt or data chunk")
	}
	var sampleBytes int
	switch {
	case format == 1 && bits == 8:
		// PCM8 (ffmpeg pcm_u8) is unsigned, unlike every wider PCM:
		// silence is 128, not 0. Reading it as signed would report a
		// silent file as full-scale DC and pass the gate.
		sampleBytes = 1
	case format == 1 && bits == 16:
		sampleBytes = 2
	case format == 1 && bits == 24:
		// PCM24 is the usual DAW/editing export (ffmpeg pcm_s24le);
		// rejecting it forced a needless re-encode just to check volume.
		sampleBytes = 3
	case format == 1 && bits == 32:
		// PCM32 (ffmpeg pcm_s32le) is the other common lossless export;
		// same width as float32, so decoding must key on format, not size.
		sampleBytes = 4
	case format == 3 && bits == 32:
		sampleBytes = 4
	case format == 3 && bits == 64:
		// float64 (ffmpeg pcm_f64le): same non-finite hazard as float32.
		sampleBytes = 8
	default:
		return rep, fmt.Errorf("unsupported WAV format %d bits %d (want PCM8/16/24/32 or float32/64)", format, bits)
	}
	var peak, sumSq float64
	var silent, clipped, count int64
	sr := io.NewSectionReader(r, dataOff, dataSize)
	buf := make([]byte, 64<<10)
	var carry []byte
	for {
		n, rerr := sr.Read(buf)
		chunk := append(carry, buf[:n]...)
		whole := len(chunk) / sampleBytes * sampleBytes
		for i := 0; i < whole; i += sampleBytes {
			var v float64
			switch {
			case format == 1 && bits == 8:
				v = (float64(chunk[i]) - 128) / 128
			case format == 1 && bits == 16:
				v = float64(int16(binary.LittleEndian.Uint16(chunk[i:]))) / 32768
			case format == 1 && bits == 24:
				// 24-bit little-endian, sign-extended via int32 shift.
				n := int32(chunk[i]) | int32(chunk[i+1])<<8 | int32(chunk[i+2])<<16
				v = float64(n<<8>>8) / 8388608
			case format == 1: // PCM32
				v = float64(int32(binary.LittleEndian.Uint32(chunk[i:]))) / 2147483648
			case bits == 32:
				v = float64(math.Float32frombits(binary.LittleEndian.Uint32(chunk[i:])))
			default: // float64
				v = math.Float64frombits(binary.LittleEndian.Uint64(chunk[i:]))
			}
			if format == 3 && (math.IsNaN(v) || math.IsInf(v, 0)) {
				// NaN/Inf 采样会污染 peak/RMS：比较全为假、JSON 编码失败，
				// 曾导致混入 NaN 的响亮音频退出码 0 且无输出。直接判解析错误。
				return rep, fmt.Errorf("non-finite float sample at index %d", count)
			}
			a := math.Abs(v)
			if a > peak {
				peak = a
			}
			sumSq += v * v
			if a < 0.00316 { // -50 dBFS
				silent++
			}
			if a >= 0.999 {
				clipped++
			}
			count++
		}
		carry = append([]byte{}, chunk[whole:]...)
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rep, rerr
		}
	}
	if count == 0 {
		return rep, fmt.Errorf("no samples")
	}
	n := float64(count)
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
