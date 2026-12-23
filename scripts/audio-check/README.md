# audio-check — 音量门禁

成片抽音轨成 WAV 后判定有没有声：peak/RMS dBFS、静音采样占比、削波占比。
与 subtitle-check（字幕黑框）、frame-check（黑边/黑尾）互补，补「视频必须有声音」一环。

## 用法

```bash
ffmpeg -v error -i out.mp4 -vn -c:a pcm_s16le /tmp/a.wav
go build -o audio-check .
./audio-check /tmp/a.wav
```

输出一行 JSON：`file, ok, duration_s, sample_rate, channels, peak_dbfs,
rms_dbfs, silence_ratio, clip_ratio, reasons`。退出码 0 通过 / 1 不通过 /
2 用法或解析错误。

默认门槛（flags 可调）：peak ≥ -20 dBFS（`-min-peak`）、RMS ≥ -40 dBFS
（`-min-rms`）、静音占比 ≤ 0.95（`-max-silence`，静音 = |sample| < -50 dBFS）、
削波占比 ≤ 0.01（`-max-clip`）。支持 PCM16/PCM24/PCM32 与 float32 WAV；float32 含
NaN/Inf 采样、或阈值 flag 非有限/占比超出 [0,1] 时判解析/用法错误（退出码 2），
不静默放行。

注：整段判定，后半段丢声这类问题要分段抽查（ffmpeg `-ss/-t` 切段逐段跑）。

流式分析：先扫 chunk 头定位 fmt/data，再逐块读 data 统计，内存恒定，
长音轨不整读、不展开采样数组；data 在 fmt 前、未知 chunk、奇数 chunk
填充都认，截断 chunk 判解析错误。
