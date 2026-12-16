# Case 18 自主混剪 Paul Atreides × FUNK POWER (Ultra Slowed)

## 想法
赢家公式同 case 17。Paul 选题时机：《Dune Part Three》临近上映
（搜索实核），演员向甜茶剪过、Paul 本人没剪过。首选 Shelby 当时
油管三出口 bot 验证/超时取不到素材，先改 Paul 本地 1080p scenepack，
Shelby 后补（case 17）。

## 实现
- 选曲：同行 Paul edit 高频 FUNK POWER (Ultra Slowed)
  （「Long live the Fighters」例），SoundCloud 取原音频。
- 结构：LONG LIVE THE FIGHTERS 长停 6s → PAUL ATREIDES 5s →
  THE SLEEPER HAS AWAKENED 5s → build 2s → drop 白闪特写
  18s（50%）→ 1s 快切 ×8 → LISAN AL GAIB 长停 5s →
  MUAD'DIB 收尾 3s。36 秒。
- 迭代到 v10：静态脸慢放/zoompan 假推镜像定格被打回，改真动态镜；
  底部黑渐变遮烧录字幕被打回，改裁干净满框；切换不生硬、不重复镜。

## 错误日志与正确结果
- 静态图慢放冒充推镜 = 定格感。修正：只用真动态源镜，推镜靠
  源片自身运动。
- 黑渐变盖字幕 = 脏。修正：裁切避开烧录字幕区，满框交付。

## 实测
v10 1080×1080 方版，拍板发布抖音混剪号（与 Shelby、Homelander
同批上号，号上作品列表验回）。
