# 11 自主混剪第三条：亚马尔 × MONTAGEM GUERREIRO (Super Slowed)

## 形式
Thornton 2026-12-14 更正的默认形式：贝特曼 Perfect Girl 版形态——长慢推特写
开场（推镜 15% 缓出）+ drop 点标志镜 + 后段 1.75s 级短切/疏密呼吸 +
标志镜长停收尾。字幕中英文混合同屏（英文短语上、中文翻译下，发光字），
不是纯中文纯英文。成品先交 Thornton 拍板，未发任何平台。

## 同行调研与选曲
调研全文：`autonomous-mixcut6/research-yamal.md`（油管约 90 条 + B站约 60 条
搜索统计，1 条油管 edit 完整下载逐帧分析，7 首候选曲 SoundCloud 实下载拍点/
RMS 分析；抖音未实看、B站画面 0 条实看，缺口已在调研里明说）。
选 MONTAGEM GUERREIRO (Super Slowed) — Avenxir, SUNJI：油管出现频次最高
（7 条唯一 edit）、B站「亚马尔 edit」榜断层第一（16.7 万播放）、已成亚马尔
标志音；drop 进得早（约 6.5s），适配 30–40s 短片。

## 选曲版本核实（实测）
- 本地 `guerreiro_super.mp3` 只有 29.8s 预览段，不够 36.4s 成片；
  `guerreiro_slowed.mp3` 是 78.7s 全曲，拍 0.65s、drop 约 6.0s。
- 解法：全曲 slowed 版 atempo=0.928571 变速（保音高）对齐 super slowed：
  拍 0.65→0.70s、小节 2.8s、drop 落 6.3–6.5s。变速后复测 RMS：
  3.5–6.0s 稀疏段 0.13–0.28 → 6.5s 跳 0.43–0.57，与 super 预览版同结构
  同相位（onset 峰 6.35/9.13/9.84/11.91…，拍相位约 0.03）。
- T4 桥人声分离（separate job）：投递到回来约 54 分钟（每小时攒批），
  T4 上跑 19.3 秒，产物 `guerreiro-no-vocals-t4.wav` /
  `guerreiro-vocals-t4.wav` 各 13.9MB、78.8s 完整。配乐主轨用 no_vocals 版
  同样 atempo 对齐 super slowed；人声轨只在 intro 3.2–6.3s 低音量点缀
  （0.31 倍、淡入淡出），drop 后纯伴奏。

## 调度（36.4s，1092 帧，30fps，拍 0.70s 网格）
- 0–6.3 开场长慢推（9 拍）：马竞 scenepack 特写 8.8–12.8s 以 0.635 倍慢放，
  推镜窗缩 15% 缓出；字幕 LAMINE YAMAL / 亚马尔。
- 6.3–9.1 drop 标志镜（4 拍）：西班牙坐地庆祝手势（54.8s 起）；
  THE WARRIOR / 战士。
- 9.1–23.1 短切 8 镜 × 1.75s（2.5 拍/镜）：马竞过人、西班牙背身 10 号过人、
  国家德比金发过人、摩纳哥干净源过人、马竞摆脱、西班牙射门、摩纳哥推进、
  西班牙人丛过人；NO ONE CAN STOP HIM / 没人拦得住他 →
  BORN TO DRIBBLE / 为过人而生。
- 23.1–26.6 呼吸长停（5 拍）：巴黎举手特写慢推 6%（方裁避开 beIN 台标）；
  REMEMBER THE NAME / 记住这个名字。
- 26.6–30.1 短切 2 镜 × 1.75s：国家德比爆发、摩纳哥拥抱特写（干净源）；
  PURE MAGIC / 纯粹的魔法。
- 30.1–36.4 收尾长停（9 拍）：皇马条背影 19 号 LAMINE YAMAL 入场
  7.2–12.0s 以 0.762 倍慢放、推镜 8%，音频 break（32–34s）落在长停里，
  尾 2.5s 淡出；LAMINE YAMAL / 亚马尔 首尾呼应。
- 全程右下半透明水印 @NkaNkOMG。

## 素材与裁切
5 条 1080p 源（清单 `autonomous-mixcut6/src-list.md`，抽帧
`frames/contact-*.jpg`）。逐镜 1fps 候选拼图亲眼挑镜，方裁避开左上记分牌/
右上台标；摩纳哥 satfeed 干净源用了 3 镜。成片逐镜抽帧复验：亚马尔可辨、
字幕可读、无大水印记分牌抢眼（国家德比镜右下 #LALIGAconEuropa 小字残留
一角，与水印重叠，不抢眼）。首版抽帧发现 3 处问题（首镜过人被 22 号挡脸、
西班牙射门镜主体贴左边缘、巴黎镜 beIN 台标残角）已换镜/移裁重渲。

## 成片规格实测
- `autonomous-mixcut6/out/yamal-guerreiro-edit.mp4`：1080×1080、30fps、
  1092 帧实数、36.400s、H.264 CRF19 + AAC 192k/48kHz、faststart
  （moov@36 在 mdat@41212 前）、约 56MB。
- 全片解码 `-f null` 零错误（rc=0，日志 0 行）。
- 未发任何平台，等 Thornton 拍板。

## 结局（2026-12-14 补记，选曲质感与丢声两课）
- v1 GUERREIRO 按频次选曲被打回：crest 6.7dB 压扁、低频 69%、旋律段
  15.6%，频次最高=被用烂。选曲标准改为看质感、刷到想点赞（FORM.md §2）。
- v2 WHINE IN BRAZIL 女声旋律好，但 62.5MB/12.8Mbps 手机预览后半段丢声；
  音频轨实测全程在。交付铁律：逐段验声 + 控体积码率（FORM.md §5）。
- v3 LUNA BALA (Slowed) 34MB 拍板：X 2132423832124498151 +
  油管 Shorts D-QT7M-mg6w + 微信群。PASSO BEM SOLTO 16s 短样留对照。
