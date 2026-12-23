// subtitle-check: 校验混剪成片抽帧图底部双语字幕黑框。
// 规矩：底部黑框、英上中下、黑底白字、不遮画面。发前抽帧跑一遍，
// 没框/框太高/框里没字都拦下。纯像素统计，零依赖单二进制。
// 用法: subtitle-check <frame.png|jpg> [更多帧...]
// 退出码: 0 全部通过 / 1 有帧不通过或打不开 / 2 用法错误
package main

import (
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
)

type Report struct {
	File           string  `json:"file"`
	Width          int     `json:"width"`
	Height         int     `json:"height"`
	BoxTopRatio    float64 `json:"box_top_ratio"`
	BoxHeightRatio float64 `json:"box_height_ratio"`
	BoxBottomGap   float64 `json:"box_bottom_gap_ratio"`
	DarkRatio      float64 `json:"dark_ratio"`
	TextRatio      float64 `json:"text_ratio"`
	Lines          int     `json:"lines"`
	OK             bool    `json:"ok"`
	Error          string  `json:"error,omitempty"`
}

const (
	darkLuma      = 40.0  // 低于此亮度算黑框像素
	brightLuma    = 180.0 // 高于此亮度算字像素
	boxRowDarkMin = 0.75  // 一行暗像素占比达到此值算黑框行（字行笔画会拉低，留余量）
	minDarkRatio  = 0.70  // 框内整体暗占比下限，防灰条冒充黑框
	scanFromRatio = 0.60  // 只扫底部 40%
	minBoxHeight  = 0.03
	maxBoxHeight  = 0.30 // 框再高就遮画面
	minBoxTop     = 0.55
	maxBottomGap  = 0.05 // 框底到画面底的留白上限：浮在画面中间的黑带不是底部字幕框
	minTextRatio  = 0.001
	maxTextRatio  = 0.45
	textRowMin    = 0.005 // 行亮像素占比达到此值算有字行
	// 解码前像素上限：真实抽帧最大 3840x4800≈18MP，50MP 留足余量；
	// 超限的图（伪造 IHDR 的解压炸弹）不解码，防几 KB 文件撑爆内存。
	maxPixels = 50_000_000
)

func luma(img image.Image, x, y int) float64 {
	r, g, b, _ := img.At(x, y).RGBA()
	return 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(b>>8)
}

// analyze 纯函数：给定一帧图，判定底部字幕黑框是否合格。
func analyze(img image.Image) Report {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	rep := Report{Width: w, Height: h}
	if w == 0 || h == 0 {
		rep.Error = "empty image"
		return rep
	}
	scanFrom := int(float64(h) * scanFromRatio)
	// 逐行暗占比，找最长连续黑框行段
	bestStart, bestLen := -1, 0
	curStart, curLen := -1, 0
	rowDark := make([]float64, h)
	for y := scanFrom; y < h; y++ {
		dark := 0
		for x := 0; x < w; x++ {
			if luma(img, b.Min.X+x, b.Min.Y+y) < darkLuma {
				dark++
			}
		}
		rowDark[y] = float64(dark) / float64(w)
		if rowDark[y] >= boxRowDarkMin {
			if curLen == 0 {
				curStart = y
			}
			curLen++
			if curLen > bestLen {
				bestStart, bestLen = curStart, curLen
			}
		} else {
			curLen = 0
		}
	}
	if bestLen == 0 {
		rep.Error = "no subtitle black box in bottom band"
		return rep
	}
	boxTop, boxBottom := bestStart, bestStart+bestLen
	rep.BoxTopRatio = float64(boxTop) / float64(h)
	rep.BoxHeightRatio = float64(bestLen) / float64(h)
	rep.BoxBottomGap = float64(h-boxBottom) / float64(h)
	// 框内统计：暗占比、字占比、字行数（亮行投影连通段）
	darkPx, brightPx := 0, 0
	lines, gap := 0, 0
	inLine := false
	for y := boxTop; y < boxBottom; y++ {
		bright := 0
		for x := 0; x < w; x++ {
			l := luma(img, b.Min.X+x, b.Min.Y+y)
			if l < darkLuma {
				darkPx++
			}
			if l > brightLuma {
				brightPx++
				bright++
			}
		}
		if float64(bright)/float64(w) > textRowMin {
			if !inLine {
				lines++
				inLine = true
			}
			gap = 0
		} else if inLine {
			gap++
			if gap >= 2 {
				inLine = false
				gap = 0
			}
		}
	}
	boxPx := float64(bestLen * w)
	rep.DarkRatio = float64(darkPx) / boxPx
	rep.TextRatio = float64(brightPx) / boxPx
	rep.Lines = lines
	switch {
	case rep.BoxHeightRatio < minBoxHeight:
		rep.Error = "subtitle box too thin"
	case rep.BoxHeightRatio > maxBoxHeight:
		rep.Error = "subtitle box too tall, covers picture"
	case rep.BoxTopRatio < minBoxTop:
		rep.Error = "subtitle box not in bottom band"
	case rep.BoxBottomGap > maxBottomGap:
		rep.Error = "subtitle box floats above bottom edge"
	case rep.DarkRatio < minDarkRatio:
		rep.Error = "subtitle box not dark enough"
	case rep.TextRatio < minTextRatio:
		rep.Error = "no text inside subtitle box"
	case rep.TextRatio > maxTextRatio:
		rep.Error = "subtitle box mostly bright, not black-box style"
	case lines < 1:
		rep.Error = "no text line detected"
	default:
		rep.OK = true
	}
	return rep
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

func checkFile(path string) Report {
	f, err := os.Open(path)
	if err != nil {
		return Report{File: path, Error: err.Error()}
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return Report{File: path, Error: "decode: " + err.Error()}
	}
	if err := checkDimensions(cfg.Width, cfg.Height); err != nil {
		return Report{File: path, Width: cfg.Width, Height: cfg.Height, Error: err.Error()}
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return Report{File: path, Error: err.Error()}
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return Report{File: path, Error: "decode: " + err.Error()}
	}
	rep := analyze(img)
	rep.File = path
	return rep
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(stderr, "用法: subtitle-check <frame.png|jpg> [更多帧...]")
		return 2
	}
	for _, a := range args {
		if len(a) > 0 && a[0] == '-' {
			fmt.Fprintln(stderr, "用法: subtitle-check <frame.png|jpg> [更多帧...]")
			return 2
		}
	}
	enc := json.NewEncoder(stdout)
	allOK := true
	for _, path := range args {
		rep := checkFile(path)
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(stderr, "write result:", err)
			return 2
		}
		if !rep.OK {
			allOK = false
		}
	}
	if !allOK {
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
