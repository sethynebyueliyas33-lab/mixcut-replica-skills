# Case 26 自主混剪 Michael Corleone × 教父华尔兹

## 想法
专属音乐先行压过同行主流：同行高播版多走 phonk/slowed，
但他一出场该响的是 Nino Rota《The Godfather Waltz》原声。
调度从人物长：局外人 → 被迫入局 → 清算 → 关门。

## 实现
- 音乐原声 41.5s 弦乐进主题标志段（避独奏小号前奏），
  原速不降速，非翻奏替代。
- 调度：军装婚礼「That's my family, Kay. It's not me.」嘴动
  原声 →「It's not personal. It's strictly business.」嘴动
  原声 → 餐厅凝视 → 枪杀（自带枪声）→ 西西里背影 →
  洗礼交叉剪（源时间戳只向前）→ 吻手礼 + 关门、Kay 回望。
- 蒙太奇全闭嘴/背影/剪影；每段连续 ≤5s；烧录字幕/台标/
  水印方裁避开，抽帧核无半截源字。
- sidechain 压浅，逐 2s 音量 -12.7~-20.6dB，台词进不猛掉。

## 实测
38.6s、1080×1080、1158 帧、7.6MB，解码零错误，无定格，
逐秒帧 hash 全唯一。拍板发布抖音 + X + 油管：X
https://twitter.com/NkaNkOMG/status/2133109469609627772，
油管 https://youtube.com/shorts/kWmzNG41zIQ（仅音频声明），
抖音 https://www.douyin.com/video/7719811007358471443。
残差：关门段只有 480p 源，HD 版多次 bot-check 未下成，
已等比放大；B站/抖音同行搜索级核对。
