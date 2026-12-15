# 08 自主混剪三做：edit 音乐味道

## 想法
二做循环结构对了，音乐被否：用了 Spotify 曲库歌（Travis Scott《MY EYES》），没有 edit 味。Thornton 令全网搜同类贝特曼 edit 的音乐/手法/画面/调度学习。

## 同行音乐清单（核实）
- INTERWORLD《METAMORPHOSIS》：sigma/Bateman edit 定义性曲目，2021-11 发行，TikTok 贝特曼 edit 标配。
- Kordhell《Murder In My Mind》、MoonDeity《NEON BLADE》：drift phonk 默认音轨。
- PlayaPhonk《PHONKY TOWN》(slowed+reverb)、TWISTED《WORTH NOTHING》(slowed+reverb)：贝特曼 edit 高频。
- Mr.Kitty《After Dark》：冷感 synth 路线；Plenka《Call Me》sigma song。
- 共同点：phonk cowbell + 808 / slowed+reverb edit audios，不是流媒体曲库的歌。来源用 YouTube edit audio 版下载。

## 手法/画面/调度
- 画面：晨间 routine、面具、名片、走廊、耳机、歪头、眯眼、大笑、持斧等标志镜，紧裁切+推镜+强锐化高对比。
- 调度：build-up 段开场镜+发光字，drop 落在循环首镜，每镜对齐 cowbell 拍点（METAMORPHOSIS drop 后峰值间隔约 0.667 秒），表情镜循环两遍，片尾水印卡。

## 实现
- 音乐：METAMORPHOSIS edit audio（36 秒版），取 7.9 秒起：build 2.6 秒走廊开场，drop（原音频 10.5 秒）对齐循环首镜。
- 循环 8 表情镜 ×2，每镜 16 帧（0.667 秒）逐拍落点，近定格慢放+推镜+锐化。
- 规格：1080×1080、24fps、347 帧、14.46 秒、H.264 CRF19 + AAC 160k + faststart，@NkaNkOMG 水印全程。

## 错误日志与正确结果
- E1：二做音乐用 Spotify 曲库歌，无 edit 味被否。改同行 edit audios（METAMORPHOSIS），drop 与拍点实测对齐后重剪。
- 教训：edit 音乐用同行 edit audios，不用 Spotify 曲库。

## 实测
- ffprobe 帧数实数 347，解码 0 错误，逐镜抽帧亲眼验主体可辨无源水印。
- 发布：https://twitter.com/NkaNkOMG/status/2132167801561620917 （读回验还在；前两版未删，等定夺）
