package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func wavPCM16(samples []int16, rate, channels int) []byte {
	var buf bytes.Buffer
	data := make([]byte, 2*len(samples))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(data[2*i:], uint16(s))
	}
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+len(data)))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(channels))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(rate))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(rate*channels*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(channels*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
	buf.Write(data)
	return buf.Bytes()
}

func sine(n int, amp float64) []int16 {
	s := make([]int16, n)
	for i := range s {
		s[i] = int16(amp * 32767 * math.Sin(2*math.Pi*440*float64(i)/44100))
	}
	return s
}

func runFile(t *testing.T, b []byte) (int, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "a.wav")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	return run([]string{p}, &out, &errb), out.String()
}

func TestNormalSinePasses(t *testing.T) {
	rc, out := runFile(t, wavPCM16(sine(44100, 0.5), 44100, 1))
	if rc != 0 {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

func TestSilenceFails(t *testing.T) {
	rc, out := runFile(t, wavPCM16(make([]int16, 44100), 44100, 1))
	if rc != 1 {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

func TestClippingFails(t *testing.T) {
	s := make([]int16, 44100)
	for i := range s {
		s[i] = 32767
	}
	rc, out := runFile(t, wavPCM16(s, 44100, 1))
	if rc != 1 {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

func TestQuietFails(t *testing.T) {
	rc, _ := runFile(t, wavPCM16(sine(44100, 0.001), 44100, 1))
	if rc != 1 {
		t.Fatalf("rc=%d", rc)
	}
}

func TestBadFileRC2(t *testing.T) {
	rc, _ := runFile(t, []byte("not a wav"))
	if rc != 2 {
		t.Fatalf("rc=%d", rc)
	}
}

func TestUsageRC2(t *testing.T) {
	var out, errb bytes.Buffer
	if rc := run(nil, &out, &errb); rc != 2 {
		t.Fatalf("rc=%d", rc)
	}
}

func TestAnalyzeFields(t *testing.T) {
	rep, err := analyze("x.wav", wavPCM16(sine(88200, 0.5), 44100, 2))
	if err != nil {
		t.Fatal(err)
	}
	if rep.DurationS != 1 || rep.Channels != 2 || rep.SampleRate != 44100 {
		t.Fatalf("rep=%+v", rep)
	}
	if rep.PeakDBFS < -6.2 || rep.PeakDBFS > -5.9 {
		t.Fatalf("peak=%v", rep.PeakDBFS)
	}
}

func wavFloat32(samples []float32, rate, channels int) []byte {
	var buf bytes.Buffer
	data := make([]byte, 4*len(samples))
	for i, s := range samples {
		binary.LittleEndian.PutUint32(data[4*i:], math.Float32bits(s))
	}
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+len(data)))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(3))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(channels))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(rate))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(rate*channels*4))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(channels*4))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
	buf.Write(data)
	return buf.Bytes()
}

func sineF32(n int, amp float64) []float32 {
	s := make([]float32, n)
	for i := range s {
		s[i] = float32(amp * math.Sin(2*math.Pi*440*float64(i)/44100))
	}
	return s
}

func TestFloat32SinePasses(t *testing.T) {
	rc, out := runFile(t, wavFloat32(sineF32(44100, 0.5), 44100, 1))
	if rc != 0 {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

// 回归：响亮音频混入单个 NaN/Inf 采样曾退出码 0 且无 JSON 输出（门禁绕过）。
func TestNonFiniteSampleRejected(t *testing.T) {
	for _, bad := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		s := sineF32(44100, 0.5)
		s[100] = bad
		if _, err := analyze("x.wav", wavFloat32(s, 44100, 1)); err == nil {
			t.Fatalf("sample %v should be rejected", bad)
		}
		if rc, _ := runFile(t, wavFloat32(s, 44100, 1)); rc != 2 {
			t.Fatalf("sample %v rc=%d want 2", bad, rc)
		}
	}
}

func TestNonFiniteFlagRejected(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.wav")
	if err := os.WriteFile(p, wavPCM16(sine(44100, 0.5), 44100, 1), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-min-peak", "NaN", p},
		{"-min-rms", "+Inf", p},
		{"-max-silence", "1.5", p},
		{"-max-clip", "-0.1", p},
	} {
		var out, errb bytes.Buffer
		if rc := run(args, &out, &errb); rc != 2 {
			t.Fatalf("args %v rc=%d want 2", args, rc)
		}
	}
}

// 流式版须与旧整读版同语义：data 在 fmt 前、未知奇数 chunk 带填充、
// data 尾随单字节忽略、截断 chunk 报错。
func TestChunkOrderPaddingAndTruncation(t *testing.T) {
	pcm := wavPCM16(sine(44100, 0.5), 44100, 1)
	fmtChunk := pcm[12:36]
	dataChunk := pcm[36:]
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4+len(fmtChunk)+len(dataChunk)+12))
	buf.WriteString("WAVE")
	buf.WriteString("JUNK")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(3))
	buf.Write([]byte{1, 2, 3, 0}) // 奇数 chunk + 填充字节
	buf.Write(dataChunk)          // data 先于 fmt
	buf.Write(fmtChunk)
	rep, err := analyze("x.wav", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if rep.DurationS != 1 || rep.PeakDBFS < -6.2 || rep.PeakDBFS > -5.9 {
		t.Fatalf("rep=%+v", rep)
	}
	if rc, _ := runFile(t, buf.Bytes()); rc != 0 {
		t.Fatalf("rc=%d", rc)
	}
	trunc := append([]byte{}, pcm[:len(pcm)-100]...)
	if _, err := analyze("x.wav", trunc); err == nil {
		t.Fatal("truncated data chunk should error")
	}
	if rc, _ := runFile(t, trunc); rc != 2 {
		t.Fatalf("trunc rc=%d want 2", rc)
	}
}

// ffmpeg 写 >2 声道 WAV 用 WAVE_FORMAT_EXTENSIBLE（tag 0xfffe，
// 真格式在 SubFormat GUID 里）；曾被当不支持格式拒掉（rc2）。
func TestExtensiblePCM16Passes(t *testing.T) {
	samples := sine(44100*6, 0.5)
	data := make([]byte, 2*len(samples))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(data[2*i:], uint16(s))
	}
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4+48+8+len(data)))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(40))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0xfffe))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(6))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(44100))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(44100*6*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(6*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(22))   // cbSize
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))   // valid bits
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0x3f)) // channel mask
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))    // SubFormat: PCM
	buf.Write([]byte{0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71})
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
	buf.Write(data)
	rep, err := analyze("x.wav", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if rep.Channels != 6 || rep.DurationS != 1 {
		t.Fatalf("rep=%+v", rep)
	}
	if rc, out := runFile(t, buf.Bytes()); rc != 0 {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
	// GUID 尾不对的 extensible 仍须拒绝，不许蒙混。
	bad := append([]byte{}, buf.Bytes()...)
	bad[12+8+39] ^= 0xff
	if _, err := analyze("x.wav", bad); err == nil {
		t.Fatal("malformed extensible GUID should error")
	}
}

// PCM24 (ffmpeg pcm_s24le / DAW export) was rejected as unsupported.
// Negative full-scale must sign-extend, not wrap to a quiet positive.
func TestPCM24SineAndNegativeFullScale(t *testing.T) {
	n := 44100
	data := make([]byte, 3*n)
	for i := 0; i < n; i++ {
		v := int32(0.5 * 8388607 * math.Sin(2*math.Pi*440*float64(i)/44100))
		data[3*i] = byte(v)
		data[3*i+1] = byte(v >> 8)
		data[3*i+2] = byte(v >> 16)
	}
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+len(data)))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(44100))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(44100*3))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(3))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(24))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
	buf.Write(data)
	rep, err := analyze("x.wav", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if rep.DurationS != 1 || rep.PeakDBFS < -6.2 || rep.PeakDBFS > -5.9 {
		t.Fatalf("rep=%+v", rep)
	}
	if rc, out := runFile(t, buf.Bytes()); rc != 0 {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
	// All samples at -8388608: peak 0 dBFS and everything clipped.
	for i := 0; i < n; i++ {
		data[3*i], data[3*i+1], data[3*i+2] = 0x00, 0x00, 0x80
	}
	copy(buf.Bytes()[44:], data)
	rep, err = analyze("x.wav", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if rep.PeakDBFS != 0 || rep.ClipRatio != 1 {
		t.Fatalf("negative full-scale rep=%+v", rep)
	}
}

// PCM32 (ffmpeg pcm_s32le) shares float32's 4-byte width; decoding must
// key on the format tag or a loud PCM32 file reads as tiny float values.
func TestPCM32SineAndNegativeFullScale(t *testing.T) {
	n := 44100
	data := make([]byte, 4*n)
	for i := 0; i < n; i++ {
		v := int32(0.5 * 2147483647 * math.Sin(2*math.Pi*440*float64(i)/44100))
		binary.LittleEndian.PutUint32(data[4*i:], uint32(v))
	}
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+len(data)))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(44100))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(44100*4))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(4))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
	buf.Write(data)
	rep, err := analyze("x.wav", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if rep.DurationS != 1 || rep.PeakDBFS < -6.2 || rep.PeakDBFS > -5.9 {
		t.Fatalf("rep=%+v", rep)
	}
	if rc, out := runFile(t, buf.Bytes()); rc != 0 {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint32(data[4*i:], 0x80000000)
	}
	copy(buf.Bytes()[44:], data)
	rep, err = analyze("x.wav", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if rep.PeakDBFS != 0 || rep.ClipRatio != 1 {
		t.Fatalf("negative full-scale rep=%+v", rep)
	}
}

func wavRaw(format, bits int, data []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+len(data)))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(format))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(44100))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(44100*bits/8))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(bits/8))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(bits))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
	buf.Write(data)
	return buf.Bytes()
}

// PCM8 (ffmpeg pcm_u8) is unsigned: silence is 128. Decoded as signed,
// a silent file would read as full-scale DC and pass the gate.
func TestPCM8UnsignedSilenceAndSine(t *testing.T) {
	n := 44100
	data := make([]byte, n)
	for i := range data {
		data[i] = byte(128 + 64*math.Sin(2*math.Pi*440*float64(i)/44100))
	}
	rep, err := analyze("x.wav", wavRaw(1, 8, data))
	if err != nil {
		t.Fatal(err)
	}
	if rep.DurationS != 1 || rep.PeakDBFS < -6.2 || rep.PeakDBFS > -5.9 {
		t.Fatalf("rep=%+v", rep)
	}
	if rc, out := runFile(t, wavRaw(1, 8, data)); rc != 0 {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
	for i := range data {
		data[i] = 128 // unsigned silence
	}
	if rc, out := runFile(t, wavRaw(1, 8, data)); rc != 1 {
		t.Fatalf("silent PCM8 rc=%d want 1 out=%s", rc, out)
	}
}

// float64 (ffmpeg pcm_f64le) carries the same NaN/Inf gate-bypass
// hazard as float32 and must be rejected the same way.
func TestFloat64SineAndNonFinite(t *testing.T) {
	n := 44100
	data := make([]byte, 8*n)
	for i := 0; i < n; i++ {
		v := 0.5 * math.Sin(2*math.Pi*440*float64(i)/44100)
		binary.LittleEndian.PutUint64(data[8*i:], math.Float64bits(v))
	}
	rep, err := analyze("x.wav", wavRaw(3, 64, data))
	if err != nil {
		t.Fatal(err)
	}
	if rep.DurationS != 1 || rep.PeakDBFS < -6.2 || rep.PeakDBFS > -5.9 {
		t.Fatalf("rep=%+v", rep)
	}
	if rc, out := runFile(t, wavRaw(3, 64, data)); rc != 0 {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
	binary.LittleEndian.PutUint64(data[800:], math.Float64bits(math.NaN()))
	if rc, _ := runFile(t, wavRaw(3, 64, data)); rc != 2 {
		t.Fatalf("NaN float64 rc=%d want 2", rc)
	}
}

func TestRF64SinePassesAndMissingDS64Rejected(t *testing.T) {
	// Build an RF64 file the way ffmpeg does for >4 GiB: RF64 magic,
	// 0xFFFFFFFF placeholder sizes, ds64 carrying the real data size.
	samples := sine(44100, 0.5)
	data := make([]byte, 2*len(samples))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(data[2*i:], uint16(s))
	}
	build := func(withDS64 bool) []byte {
		var buf bytes.Buffer
		buf.WriteString("RF64")
		_ = binary.Write(&buf, binary.LittleEndian, uint32(0xffffffff))
		buf.WriteString("WAVE")
		if withDS64 {
			buf.WriteString("ds64")
			_ = binary.Write(&buf, binary.LittleEndian, uint32(28))
			_ = binary.Write(&buf, binary.LittleEndian, uint64(0))         // riffSize64
			_ = binary.Write(&buf, binary.LittleEndian, uint64(len(data))) // dataSize64
			_ = binary.Write(&buf, binary.LittleEndian, uint64(len(samples)))
			_ = binary.Write(&buf, binary.LittleEndian, uint32(0)) // table length
		}
		buf.WriteString("fmt ")
		_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(44100))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(88200))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(2))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
		buf.WriteString("data")
		_ = binary.Write(&buf, binary.LittleEndian, uint32(0xffffffff))
		buf.Write(data)
		return buf.Bytes()
	}
	if rc, out := runFile(t, build(true)); rc != 0 {
		t.Fatalf("RF64 rc=%d out=%s", rc, out)
	}
	if rc, _ := runFile(t, build(false)); rc != 2 {
		t.Fatalf("RF64 without ds64 rc=%d want 2", rc)
	}
}
