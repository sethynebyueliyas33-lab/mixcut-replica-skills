# Concat 对比实录（2026-12-13）

## 对象
- jub0t/Concat v0.2.14：免费开源 CapCut/剪映替代，Rust 原生，多轨/关键帧/特效/标题/自动字幕/TTS/抠像，4K 导出，无账号无水印，内置 MCP（`concat --mcp`）+ JSON-RPC。27100 stars / 3345 forks，2026-12-13 仍在更新，beta。

## 实测（以对方仓库为基准剪一条）
- 官方 AppImage 解包，MCP headless 驱动：50 工具全列出，concat_version 正常。
- 剪贝特曼 6 镜方版：1080×1080@24，216 帧，9.000s，H.264+AAC，水印标题在。切镜/trim/move/transform/title/export 全走 Concat MCP，未用旧成片。
- 卡点：导出需 Vulkan 渲染器，云端无 GPU → lavapipe 软件渲染解决（见 pipelines E8）。16:9 素材进方版默认 fit 黑边，需 clip_transform scale 1.78 填满；标题默认在视频轨下，需 above=true。

## 与本仓库区别
| | Concat | mixcut-replica-skills |
|---|---|---|
| 定位 | 通用剪辑器（剪映替代）+ MCP | 逐帧复刻方法论 + 实录 + 链路 |
| 强项 | 多轨/特效/字幕/TTS/快速出片，动嘴剪 | 帧对齐、字幕逐字量测、兜底披露、找源/下载/发布全链路 |
| 不做 | 不找源、不量测原片、不保证 1:1 | 不是剪辑器，不提供时间线 UI |
| 关系 | 手 | 脑；已装入工具链常驻，分工见 pipelines §6 |

## 结论
日常剪片 Concat 好用（快、全、免费无水印）；1:1 复刻仍走本仓库路数。两者叠用：Concat 出粗剪/通用活，复刻活手工逐帧。

- 发布：https://twitter.com/NkaNkOMG/status/2132104675034054739（引用 @fzc8848848，验回还在）
