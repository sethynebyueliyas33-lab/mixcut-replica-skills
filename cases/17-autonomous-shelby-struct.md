# Case 17 自主混剪 Thomas Shelby × STRUCT (Slowed)

## 想法
冷脸反英雄赢家公式（小丑 1265 / 贝特曼 1054 播放验证）：同行高频
slowed 配乐 + 判词 hook 长停 + drop 落约 50% + 快切 + 标志镜长停
+ 名字收尾，36 秒，中英混合字幕。Shelby 此前因油管 bot 验证没剪成，
本轮 scenepack 1080p 取到源。

## 实现
- 选曲：UdieNnx《STRUCT (Slowed)》。网易云外链取源失败（返回 HTML），
  改油管同曲 slowed 版取源，时长 121.088s 与网易云 121.048s 吻合，
  确认是原音频不是替代版。
- 音频结构实测：11s 静 → 12–28s build（-12dB）→ 29.0s drop
  （-7.4dB）→ 45s break。取 11–47s，drop 落成片 18.0s = 50%。
- 结构：判词长停 6s（I DO NOT PAY FOR SUITS）→ 白底举枪 5s →
  THOMAS SHELBY 5s → build 2s → drop 白闪 2s → 1s 快切 ×8 →
  BY ORDER OF THE PEAKY BLINDERS 标志长停 5s → 名字收尾 3s。

## 错误日志与正确结果
- 网易云外链返回 HTML 不是音频。修正：跨平台同曲取源，用时长
  吻合（差 0.04s）核对是同一版原音频，再进剪辑。

## 实测
1080×1080 方版成片，拍板后发布至抖音混剪号与群/X/油管线
（与 Paul、Homelander 同批上号）。
