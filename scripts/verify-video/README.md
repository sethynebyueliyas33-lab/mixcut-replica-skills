# verify-video

Go 版视频验收 CLI，`scripts/verify_video.py` 的等价替代并更健壮：数帧、解码检查、与原片帧差/时长差对照，单行 JSON 输出，方便脚本判定。

## 构建

需要 Go 1.23+，运行时依赖 `ffprobe` / `ffmpeg`（PATH 中，或用环境变量指定）。

```bash
cd scripts/verify-video
go build -o verify-video .
```

## 运行

```bash
./verify-video 成片.mp4            # 只验成片
./verify-video 成片.mp4 原片.mp4    # 额外对照原片帧差/时长差
FFPROBE=/path/ffprobe FFMPEG=/path/ffmpeg ./verify-video 成片.mp4
```

输出示例（单行 JSON）：

```json
{"file":"成片.mp4","probe":{"width":1080,"height":1920,"codec":"h264","frames":300,"duration_sec":10.5,"size_bytes":123456},"decode_exit":0,"decode_error":"clean","ok":true}
```

带原片时多 `compare` 字段：`frames_diff`、`duration_diff_sec`、`original`（原片 probe）。

## 退出码

| 码 | 含义 |
|---|---|
| 0 | `ok:true`：解码零报错、实读帧数 > 0、无 probe 错误 |
| 1 | `ok:false`：解码失败、零帧、ffprobe 失败或 JSON 解析失败（`error` 字段写明） |
| 2 | 参数错误（0 个或超过 2 个参数），用法打到 stderr |

## 与 verify_video.py 对照

| 维度 | verify_video.py | verify-video（Go） |
|---|---|---|
| 输出 | ffprobe 原始 JSON 两段打印 + `decode_exit` 行 | 单行结构化 JSON（probe/decode/compare/ok） |
| ok 判定 | 无，靠人看 | 有：`decode_exit==0 && decode_error=="clean" && frames>0 && error==""`（ffmpeg 常带解码报错仍退出 0，只看退出码会放行坏片） |
| 原片对照 | 参数收了但未实现 | 实现：帧差、时长差、原片 probe |
| 超时 | ffprobe 120s / ffmpeg 600s | 同（context.WithTimeout） |
| 工具路径 | 写死 PATH | `FFPROBE` / `FFMPEG` 环境变量可覆盖 |
| 部署 | 需 Python 运行时 | 单二进制，无运行时依赖 |

## 测试

```bash
go vet ./... && go test ./...
```

单测用假 ffprobe/ffmpeg 脚本注入（`FFPROBE`/`FFMPEG` 指向临时脚本），覆盖：正常通过、解码失败、坏 JSON、参数错误、原片对照、零帧判 `ok:false`、退出 0 但 stderr 有解码报错判 `ok:false`、stderr 截断上限。
