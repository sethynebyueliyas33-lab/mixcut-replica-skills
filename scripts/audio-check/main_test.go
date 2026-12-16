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
