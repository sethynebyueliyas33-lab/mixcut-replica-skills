# frame-check

抽帧黑边/黑尾校验（Go 单二进制，零依赖）。成片铺满不留黑边、尾段不许黑尾，这道门禁机器先过一遍：letterbox/pillarbox 黑边、纯黑帧（黑尾）直接拦下。与 `subtitle-check` 互补——字幕黑框里有字，行暗像素占比不到 99%，不会被误判为黑边。

## 用法

```bash
# 抽帧：首帧、中段、尾帧前一秒各一帧（尾帧最容易藏黑尾）
ffmpeg -ss 0.5 -i out.mp4 -frames:v 1 head.png
ffmpeg -ss 5 -i out.mp4 -frames:v 1 mid.png
ffmpeg -sseof -1 -i out.mp4 -frames:v 1 tail.png

cd scripts/frame-check && go build -o frame-check .
./frame-check head.png mid.png tail.png
```

逐帧输出一行 JSON：`file`、`width`、`height`、`mean_luma`（全帧平均亮度 0~255）、`black_ratio`（暗像素占比）、`border_top`/`border_bottom`/`border_left`/`border_right`（四边连续黑边占比）、`ok`、`error`（通过时省略）。

退出码：0 全部通过 / 1 有帧不通过或打不开 / 2 用法错误。输入只认 PNG/JPG 抽帧图，不直接吃视频，先用上面的 ffmpeg 抽帧。

## 判定标准

| 项 | 标准 | 原因 |
|---|---|---|
| 暗像素 | luma < 16 | 近黑即算黑，容编码噪声 |
| 黑边行/列 | 行/列暗像素占比 ≥ 0.99，从边缘连续计 | 实心黑条才算边，字幕框有字不触发 |
| 单边黑边 | ≤ 0.03 | 铺满交付，3% 内是裁切余量 |
| 对边合计 | 上下 ≤ 0.05、左右 ≤ 0.05 | letterbox/pillarbox 拦截 |
| 全帧暗占比 | < 0.98 且 mean_luma ≥ 4 | 纯黑帧/黑尾拦截 |

注意：夜景、黑场转场帧本身接近纯黑会误拦——抽帧避开转场黑场，挑正常画面段；尾帧抽 `-sseof -1` 是查黑尾，别拿片尾淡出最后一帧当正常帧。1:1 复刻照原片带黑边的，不跑这道门禁，人工判断。

## 测试

```bash
go vet ./... && go test ./...
```

合成帧覆盖：正常帧通过、letterbox 失败、pillarbox 失败、纯黑失败、字幕黑框带字通过、1% 薄边通过、退出码 0/1/2。
