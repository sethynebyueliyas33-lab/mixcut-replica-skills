// frame-check: 抽帧黑边/黑尾门禁（Go 单二进制，零依赖）。
// 判定 letterbox/pillarbox 黑边与纯黑帧（黑尾），与 subtitle-check 互补：
// 字幕黑框里有字、行暗占比 <99%，不会被误判为黑边。
// 用法: frame-check frame1.png [frame2.jpg ...]
package main

import (
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
)

const (
	darkLuma      = 16   // luma < 16 算暗像素
	darkLineRatio = 0.99 // 行/列暗像素占比 >= 99% 算黑边行/列
	maxBorder     = 0.03 // 单边黑边占比上限
	maxBorderPair = 0.05 // 对边（上下/左右）合计上限
	maxBlackRatio = 0.98 // 全帧暗像素占比上限（纯黑帧拦截）
	minMeanLuma   = 4.0  // 全帧平均 luma 下限
	// 解码前像素上限：真实抽帧最大 3840x4800≈18MP，50MP 留足余量；
	// 超限的图（伪造 IHDR 的解压炸弹）不解码，防几 KB 文件撑爆内存。
	maxPixels = 50_000_000
)

type Result struct {
	File         string  `json:"file"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	MeanLuma     float64 `json:"mean_luma"`
	BlackRatio   float64 `json:"black_ratio"`
	BorderTop    float64 `json:"border_top"`
	BorderBottom float64 `json:"border_bottom"`
	BorderLeft   float64 `json:"border_left"`
	BorderRight  float64 `json:"border_right"`
	OK           bool    `json:"ok"`
	Error        string  `json:"error,omitempty"`
}

func round4(v float64) float64 { return math.Round(v*10000) / 10000 }

func lumaAt(img image.Image, x, y int) float64 {
	r, g, b, _ := img.At(x, y).RGBA() // 16-bit
	return (299*float64(r>>8) + 587*float64(g>>8) + 114*float64(b>>8)) / 1000
}

func analyze(img image.Image) Result {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	res := Result{Width: w, Height: h}
	if w == 0 || h == 0 {
		res.Error = "empty image"
		return res
	}
	rowDark := make([]int, h)
	colDark := make([]int, w)
	var sum float64
	black := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			l := lumaAt(img, b.Min.X+x, b.Min.Y+y)
			sum += l
			if l < darkLuma {
				black++
				rowDark[y]++
				colDark[x]++
			}
		}
	}
	res.MeanLuma = round4(sum / float64(w*h))
	res.BlackRatio = round4(float64(black) / float64(w*h))

	edge := func(counts []int, total int, reverse bool) float64 {
		n := 0
		for i := 0; i < len(counts); i++ {
			idx := i
			if reverse {
				idx = len(counts) - 1 - i
			}
			if float64(counts[idx])/float64(total) >= darkLineRatio {
				n++
			} else {
				break
			}
		}
		return round4(float64(n) / float64(len(counts)))
	}
	res.BorderTop = edge(rowDark, w, false)
	res.BorderBottom = edge(rowDark, w, true)
	res.BorderLeft = edge(colDark, h, false)
	res.BorderRight = edge(colDark, h, true)

	res.OK = res.BlackRatio < maxBlackRatio &&
		res.MeanLuma >= minMeanLuma &&
		res.BorderTop <= maxBorder && res.BorderBottom <= maxBorder &&
		res.BorderLeft <= maxBorder && res.BorderRight <= maxBorder &&
		res.BorderTop+res.BorderBottom <= maxBorderPair &&
		res.BorderLeft+res.BorderRight <= maxBorderPair
	return res
}

// checkDimensions 在真正解码前拦超大图：Decode 会按头部尺寸先分配
// 整帧像素，伪造大尺寸的几 KB PNG 就能把内存打爆。
func checkDimensions(w, h int) error {
	if w <= 0 || h <= 0 {
		return fmt.Errorf("empty image %dx%d", w, h)
	}
	if int64(w)*int64(h) > maxPixels {
		return fmt.Errorf("image too large: %dx%d exceeds %d pixels", w, h, maxPixels)
	}
	return nil
}

func checkFile(path string) Result {
	f, err := os.Open(path)
	if err != nil {
		return Result{File: path, Error: err.Error()}
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return Result{File: path, Error: err.Error()}
	}
	if err := checkDimensions(cfg.Width, cfg.Height); err != nil {
		return Result{File: path, Width: cfg.Width, Height: cfg.Height, Error: err.Error()}
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return Result{File: path, Error: err.Error()}
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return Result{File: path, Error: err.Error()}
	}
	res := analyze(img)
	res.File = path
	return res
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: frame-check frame1.png [frame2.jpg ...]")
		return 2
	}
	for _, a := range args {
		if len(a) > 0 && a[0] == '-' {
			fmt.Fprintln(stderr, "usage: frame-check frame1.png [frame2.jpg ...]")
			return 2
		}
	}
	enc := json.NewEncoder(stdout)
	allOK := true
	for _, path := range args {
		res := checkFile(path)
		if err := enc.Encode(res); err != nil {
			fmt.Fprintln(stderr, "write result:", err)
			return 2
		}
		if !res.OK {
			allOK = false
		}
	}
	if !allOK {
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
