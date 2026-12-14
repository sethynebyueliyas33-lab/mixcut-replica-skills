// verify-video: Go 版视频验收 CLI，等价 verify_video.py 并更健壮。
// 用法: verify-video <成片.mp4> [原片.mp4]
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Probe struct {
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Codec       string  `json:"codec"`
	Frames      int64   `json:"frames"`
	DurationSec float64 `json:"duration_sec"`
	SizeBytes   int64   `json:"size_bytes"`
}

type Compare struct {
	FramesDiff      int64   `json:"frames_diff"`
	DurationDiffSec float64 `json:"duration_diff_sec"`
	Original        Probe   `json:"original"`
}

type Report struct {
	File        string   `json:"file"`
	Probe       *Probe   `json:"probe,omitempty"`
	DecodeExit  int      `json:"decode_exit"`
	DecodeError string   `json:"decode_error,omitempty"`
	Compare     *Compare `json:"compare,omitempty"`
	Error       string   `json:"error,omitempty"`
	OK          bool     `json:"ok"`
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

type rawProbe struct {
	Streams []struct {
		Width       int    `json:"width"`
		Height      int    `json:"height"`
		CodecName   string `json:"codec_name"`
		NbReadFrame string `json:"nb_read_frames"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
		Size     string `json:"size"`
	} `json:"format"`
}

func probe(path string) (*Probe, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, envOr("FFPROBE", "ffprobe"),
		"-v", "error", "-count_frames", "-select_streams", "v:0",
		"-show_entries", "stream=width,height,nb_read_frames,codec_name",
		"-show_entries", "format=duration,size", "-of", "json", path).Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe: %w", err)
	}
	var raw rawProbe
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, fmt.Errorf("ffprobe json: %w", err)
	}
	p := &Probe{}
	if len(raw.Streams) > 0 {
		s := raw.Streams[0]
		p.Width, p.Height, p.Codec = s.Width, s.Height, s.CodecName
		p.Frames, _ = strconv.ParseInt(s.NbReadFrame, 10, 64)
	}
	p.DurationSec, _ = strconv.ParseFloat(raw.Format.Duration, 64)
	p.SizeBytes, _ = strconv.ParseInt(raw.Format.Size, 10, 64)
	return p, nil
}

func decodeCheck(path string) (int, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, envOr("FFMPEG", "ffmpeg"), "-v", "error", "-i", path, "-f", "null", "-")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = -1
		}
	}
	msg := strings.TrimSpace(stderr.String())
	if len(msg) > 500 {
		msg = msg[:500]
	}
	if code == 0 && msg == "" {
		msg = "clean"
	}
	return code, msg
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 || len(args) > 2 {
		fmt.Fprintln(stderr, "用法: verify-video <成片.mp4> [原片.mp4]")
		return 2
	}
	rep := Report{File: args[0], DecodeExit: -1}
	p, err := probe(args[0])
	if err != nil {
		rep.Error = err.Error()
		json.NewEncoder(stdout).Encode(rep)
		return 1
	}
	rep.Probe = p
	rep.DecodeExit, rep.DecodeError = decodeCheck(args[0])
	if len(args) == 2 {
		if orig, err := probe(args[1]); err == nil {
			rep.Compare = &Compare{FramesDiff: p.Frames - orig.Frames, DurationDiffSec: p.DurationSec - orig.DurationSec, Original: *orig}
		} else {
			rep.Error = "original probe: " + err.Error()
		}
	}
	rep.OK = rep.DecodeExit == 0 && p.Frames > 0 && rep.Error == ""
	json.NewEncoder(stdout).Encode(rep)
	if !rep.OK {
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
