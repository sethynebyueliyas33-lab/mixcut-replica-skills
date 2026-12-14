# 10 自主混剪：Joker Phoenix 版第二条，Memory Reboot 短 edit 型

## 想法
Joker（2019 Phoenix 版）自主混剪第二条。先实看同行再选曲，调研全文
`autonomous-mixcut5/research-joker.md`：实际下载分析 26 条（油管 13 + B站 13，
剔除 1 条莱杰版），有效 25 条。

## 同行统计（分口径）
- 全样本条数/播放量王：Indila《Dernière Danse》家族 3 条、合计约 4.0 亿播放，
  但那是长视频 BGM 循环型（平均镜长 6.46s），同质化最重。
- 短 edit 子集（≤60s，11 条）最高频：VØJ x Narvent《Memory Reboot》2 条
  （油管 Smile 版 slowed 36s + B站 Happy 版 35s），其余各 1 条。
- 短 edit 版本形态：slowed / slowed+reverb / super slowed 占 6–7/11。
- 调度型（短 edit）：前 40–55% 台词长镜慢推 + 白/红发光字幕，drop 落约
  44–53%，之后 0.5–1.5s 快切循环标志镜。Smile 版 19s drop（53%）、
  Happy 版 15s drop（44%）、Solitude 版 9s drop（41%）。

## 选曲与版本核实（拍点实测，别只看标题）
- 油管 PO token 路下载 Memory Reboot slowed 版原音频（230s，官方 slowed 3:56 档）。
- 实测拍点周期：官方 slowed 0.845s；同行两条 Phoenix 版（Smile / Happy）
  drop 后周期都是 1.01s。比值 1.195，正好等于官方 over slowed（4:42）/
  slowed（3:56）的时长比——同行标题写 slowed，实际跑的是 over slowed 档的
  edit audio 速度（即「perfectly slowed (audio edit)」那一档）。
- 处理：把下载的 slowed 原音频按 0.8368 变速到同行档，复测周期 1.01s 与
  同行一致，RMS 前段渐强、约 15s 进满格。剪辑网格按 1.01s 一拍、相位
  0.87s 起拍对齐。

## 调度（36.22s，864 帧，24fps，1080×1080）
- 前段 16.02s（44.2%）三长镜慢推（推镜 9%）+ 发光字幕（白字+红关键词，
  量同行 Smile 版样式）：
  - 手指撑嘴特写 6.93s，「PUT ON A HAPPY FACE」（HAPPY 红）
  - 化妆刷唇特写 5.05s，「SHE ALWAYS TELLS ME TO SMILE」（SMILE 红）
  - 脱口秀近景笑 4.04s，「MY LIFE IS NOTHING BUT A COMEDY」（COMEDY 红）
- drop 落 16.02s（44.2%）对齐楼梯舞入场，后段 20 拍快切循环 20 镜：
  楼梯舞（2 拍）→ 厕所镜前 → 警车窗 → 血笑手指 → 脱口秀幕布入场 →
  厕所绿光侧脸 → 楼梯张臂 → 地铁抽烟/厕所撑镜（各半拍）→ 血笑摸嘴 →
  脱口秀仰头笑 → 楼梯俯拍 → 化妆间/厕所舞（各半拍）→ 人群血笑张臂 →
  楼梯舞近景 → 警车躺倒 → 楼梯舞 → 蓝光抽烟特写 → 血笑张臂收尾（2 拍）。
  镜长 0.51–2.02s，主体逐镜裁切居中。
- @NkaNkOMG 水印全程半透明右下；尾 1s 画面淡出、1.5s 音频淡出。

## 成片规格与实测
- 1080×1080、24fps、864 帧实数、36.22 秒、H.264 CRF19 + AAC 192k +
  faststart（moov 在 mdat 前实测），11.1MB。
- 素材：1920×1080 scenepack + 厕所舞/面具笑补片，均无源水印；逐镜抽帧
  亲眼验主体可辨、字幕可读、水印全程在（修掉 2 镜主体出画/背头暗镜）。
- 整片解码 0 错误。

## 发布
- X：https://twitter.com/NkaNkOMG/status/2132324469385630194
  （x_upload_seq 上传等 25 秒后发，x_read 读回验还在，1080×1080 视频已挂上）
- YouTube 简报：`autonomous-mixcut5/youtube-upload-brief.md`（Shorts 优先，未发）

## 错误日志与正确结果
- E1：标题写 slowed ≠ 实际速度。官方 slowed 周期 0.845s、同行实测 1.01s，
  差 1.195 倍=over slowed 档。改：下载 slowed 原音频后变速到同行档并复测
  周期一致才剪。教训：edit audio 版本用拍点周期核对，不只看标题（同 09）。
- E2：台湾出口断、yt-dlp 搜索 API 超时。改：走悉尼 socks 出口 + bgutil
  PO token 直下已知视频 ID，搜索改网页搜索拿 ID。
- E3：逐镜抽帧发现 2 镜主体出画/背头暗镜。改：换镜重渲该段再出片，
  抽帧复验通过。

## v2 改版（2026-12-13 Thornton 令：字幕换中文 + 调度升级，先拍板后发）
- 字幕：前段三句发光字幕换中文——「戴上快乐的面具」「她总是让我微笑」「我的人生不过是一场喜剧」，白字红关键词发光样式不变。
- 调度升级（对照同行高赞短 edit 再学一轮）：
  - 长镜推镜幅度 9%→15% 缓出（前快后慢），同行长镜慢推型靠推镜撑情绪，幅度太小等于没推。
  - drop 落 44%（16.02s）不变，drop 首镜楼梯舞 2 拍立住 + punch-in 快推。
  - drop 后镜长不再均匀 1 拍：2/1/1.5/1 疏 → 半拍密 → 尾段半拍加速，疏密变化才有呼吸；均匀镜长是上一版调度平的根源。
  - 标志镜位置：楼梯舞卡 drop、血笑终镜 3 拍长停收尾 punch-in，终镜长停是记忆点。
- 持续迭代规矩：每条自主混剪交付后按 Thornton 反馈 + 同行新样本更新调度规律，下一条直接按更优调度走。
- 成片 out/joker-memory-reboot-edit-v2-cn.mp4，1080×1080、865 帧、36.0s，未发布等拍板。

## 结局（2026-12-14 补记）
- 先拍板后发由此立规：v1 未拍板先发 X（2132324469385630194）被令删除，
  油管上传中途叫停；v2 中文字幕版拍板后发 X 2132380397669658862 +
  油管 Shorts exdmxwlL3-Y（音频版权主张，不影响范围）+ 微信群。
- 字幕后续更正为中英混排为默认（FORM.md §1），纯中文仅此一条。
