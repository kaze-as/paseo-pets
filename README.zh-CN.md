# Paseo Pets

[English](README.en.md) | **简体中文** | [繁體中文](README.md)

一只住在 Windows 桌面上的桌宠，会跟着 [Paseo](https://paseo.sh) agent 的工作状态切换动画：agent 在跑时她在忙，等你确认时她会叫你，跑完了她会汇报。

不接 Paseo 也能单独养：会自己走来走去、可以拖、可以甩、会碎碎念、能聊天，也会念出来。

桌宠本体用 Go + [MyGo](https://mygo.run) 编写，是原生窗口，不用 Electron 也没有 webview。

> 桌宠程序本身的菜单、设置和台词是繁体中文，下文引用的菜单名称照原文保留。Paseo 插件的文字会跟随 Paseo 的界面语言（英文、简体中文或繁体中文）。

## 项目组成

| 目录 | 内容 |
| --- | --- |
| `pet/` | 桌宠本体（`pets.exe`），在 `127.0.0.1:47321` 接收状态 |
| `plugin/` | Paseo 插件，把 agent 状态和额度发给桌宠，并提供「启动桌宠」命令 |

## 快速开始

需要 Windows 10/11、Go 1.27.4 以上；要接 Paseo 的话，另外需要 Paseo 0.20.3 以上和 Node.js。

```powershell
# 1. 编译并启动桌宠
cd pet
go build -ldflags "-H windowsgui -X runtime.godebugDefault=asyncpreemptoff=1" -o pets.exe .
.\pets.exe

# 2. 安装 Paseo 插件（只需一次）
cd ..\plugin
npm install
paseo plugin install .
```

插件也已上架 Paseo 插件市场，名称是 **Paseo Pets**。市场只会安装插件，`pets.exe` 仍要自己编译，并用环境变量 `PETS_EXE` 指向它。

装好插件后，在 Paseo 侧边栏底部或 Ctrl+K 命令面板选「启动桌宠」即可；桌宠已经开着时不会重开。

> 编译参数里的 `asyncpreemptoff=1` 会关掉 Go 改写线程寄存器的抢占方式，避免卡巴斯基把 exe 误判为漏洞攻击（PDM:Exploit）而删除。

## 配合 Paseo 使用

### 状态与动画

| 状态 | 桌宠会做什么 |
| --- | --- |
| `working` | 轮流播放思考、忙碌、归档 |
| `waiting` | 播放等待确认，提醒你回去看 |
| `done` / `failed` | 播放一次完成或失败，再回到闲置 |
| `idle` | 自主活动或待机 |

同时有多个 agent 时，主桌宠按「等待确认 > 工作 > 最近一轮的完成或失败 > 闲置」决定播放什么。90 秒没收到任何状态，也会回到闲置。

### 每个 agent 一只小桌宠

创建对话时不会新增小桌宠。Paseo agent 开始工作或等待确认时，屏幕底部会出现一只 300 px 的小桌宠，显示该 agent 的状态。后台 agent 不会出现。

Paseo 报告对话内的子代理正在执行时，每个子代理各有一只小桌宠，主对话暂时让位。三个子代理同时工作就有三只工作中的小桌宠。主对话需要确认时会另外出现，子代理全部结束后则按主对话的状态显示。

工作完成后小桌宠会保留 10 秒，失败后保留 30 秒，取消或归档时立即关闭。倒计时中又开始工作或等待确认，会取消倒计时。自动关闭后，下次工作会再出现。连续 90 秒没收到同步也会自动关闭。

手动关掉的 agent 小桌宠在本次运行期间会保持关闭，直到该 agent 归档。主桌宠和右键手动新增的桌宠不受自动关闭影响。

### 状态台词

agent 开始工作、需要确认、完成或失败时，对应的小桌宠头上会冒出一句台词（例如「收到！開始幫主人處理囉」）。同一时间有好几个 agent 换状态时，主桌宠只念最重要的那一句（等待确认 > 失败 > 完成 > 工作）。

台词可以在配置文件的 `stateLines` 修改；朗读可以在「對話設定…」的「念出工作狀態台詞」关掉。

## 怎么玩

### 鼠标

- **拖动**：移到想要的位置，下次打开会记住。
- **甩抛**：拖着快速松开，角色会被甩出去，受重力落下、撞到屏幕边缘会反弹并压扁；撞得太重会头晕。
- **点击**：播放音效和一段随机反应动画，播完回到原来的状态；睡着时点一下会叫醒。

触摸屏也能用。

### 右键菜单

| 菜单项 | 作用 |
| --- | --- |
| 新增桌寵／關閉這隻／關閉所有小桌寵 | 多加一只自由活动的小桌宠，或把小桌宠关掉；数量会记住，重开后恢复 |
| 顯示額度 | 头顶显示各账号额度并播放额度动画，见〈额度〉 |
| 查詢天氣 | 显示当前天气、今天最高最低温和降雨概率 |
| 碎碎念／對話… | 说一句话，或打开聊天窗口，见〈碎碎念与对话〉 |
| 睡覺／叫醒 | 入睡 → 循环睡觉 → 起床；睡着时不会自主活动，也不碎碎念 |
| 取名… | 修改桌宠的名字（默认「溟月」） |
| 自主活動、自主活動頻率… | 开关自主活动，或调整频率和走路距离 |
| 對話設定… | 模型、人设、碎碎念、朗读、配图 |
| 大小 | 小 300／中 400／大 500／特大 600 px 宽，脚的位置不变 |
| 甩拋、自動碎碎念、念出來、點擊音效、常駐顯示額度 | 各功能的开关 |
| 置頂 | 所有桌宠与对话气泡是否置顶 |
| 隱藏桌寵（從托盤叫回） | 收起所有桌宠，之后从系统托盘叫回来 |
| 重新載入設定 | 重新读取 `config.json` |
| 退出 | 关闭桌宠 |

### 系统托盘

任务栏右下角有一个蓝色圆脸图标。Windows 默认会把它收在 `^` 里，可以拖到任务栏上常驻。

- **左键**：显示／隐藏所有桌宠。隐藏期间新开的小桌宠也保持隐藏；重新显示时不会抢走焦点。
- **右键**：「顯示桌寵」、「置頂」两个勾选项，以及「退出」。

## 她自己会做的事

### 自主活动

闲着的时候会先发呆一阵（默认 10~30 秒），再按权重抽一个动作：转身、走路，或播放小动作、玩耍、吃东西、应景、文字等动画。

走路会随机选水平、垂直或斜向，碰到屏幕工作区的边界会自动缩短路程；被拖动或 agent 开始工作时会停下来。

「自主活動頻率…」可以调发呆秒数、各类动作的比重和每种走路的距离，界面会实时算出走路大约占多少比例、平均几分钟走一次，点「儲存」立刻生效。

### 额度

插件会从 Paseo 读取各账号的用量，每 5 分钟最多一次，agent 跑完一轮后也会更新。插件要等第一次有 agent 跑过才拿得到 Paseo 连接，在那之前气泡会显示提示。

- **额度气泡**：例如 `Claude 5h 26% wk 5%`，按用量显示绿、黄、红。默认只在选「顯示額度」时出现，也能设成常驻。
- **额度动画**：取所有账号里用量最高的百分比分档，从钱袋满溢、如常、皱眉数钱、告急到分文不剩。换档时播一次，没换档就每 30 分钟提醒一次；角色在忙的话会等闲下来再播。

### 天气

用出口 IP 粗略定位，通过 [ipwho.is](https://ipwho.is) 和 [Open-Meteo](https://open-meteo.com) 查询，不需要 API key；30 分钟内重查会沿用上次的结果。下雪时，角色闲着就会去堆雪人。

### 碎碎念与对话

- **模型**：默认用本机已登录的 Claude Code CLI（Haiku）。也可以在「對話設定…」改用任何 OpenAI 格式（`/chat/completions`）的 API，例如 OpenAI、DeepSeek、OpenRouter 或本机 Ollama；填好地址、API Key 和模型后可以点「測試連線」。
- **模型看得到什么**：你这次说的话、最近几轮对话、当地时间，以及按 IP 粗定位的天气摘要。
- **自动碎碎念**：默认每 20~40 分钟随机说一句，右键可以关掉。
- **朗读**：对话回复和手动碎碎念默认会念出来，用的是微软 Edge 在线神经语音（默认音色「晓伊」）。气泡会等念完才收起，每则回复旁也有「朗讀」按钮。
- **聊天窗口**：可以换字体（内置粉圆体、微软雅黑、楷体、宋体、Comic Sans、系统默认）和字号，设置会记住。最近 1,000 条消息存在 `%APPDATA%\Pets\chat.json`。
- **配图**：把 PNG、JPEG 或 GIF 放进 `%APPDATA%\Pets\stickers\`，桌宠就会替回复挑图，头顶先显示图片、下方接文字。可以在「對話設定…」开关，每则最多 1~6 张（默认 1 张），同一则不会重复。
  - **分类文件夹**：`stickers\` 下的第一层子文件夹是一个分类（例如 `stickers\开心\`），模型挑分类后从里面随机抽一张，更深的子文件夹也算在同一分类。直接放在 `stickers\` 的图则按文件名挑。名称以 `.` 开头的文件夹会跳过。
  - 提示里最多列出 60 个分类和图片，超过时每次对话随机抽一批，所有图都有机会被选中。

## 隐私

桌宠会把下列数据发到外部服务，不想要的话可以把对应功能关掉：

| 发送的内容 | 发到哪里 | 什么时候 |
| --- | --- | --- |
| 你的出口 IP | ipwho.is、Open-Meteo | 查天气、碎碎念或对话时取天气摘要 |
| 对话内容、最近几轮记录、时间、天气摘要 | 你设置的模型（Claude Code CLI 或 API） | 对话、碎碎念 |
| 要念出来的文字 | 微软 Edge 语音服务 | 开启朗读时 |

API Key 以明文存在 `config.json` 的 `chat.api`，请别把配置文件分享出去。

## 设置

配置文件在 `%APPDATA%\Pets\config.json`，第一次运行时自动生成。大部分项目都能从右键菜单修改；直接编辑文件后，请右键选「重新載入設定」。旧版配置文件（英文动画名）会自动换成新的动画列表，其他设置保留。

<details>
<summary>通用</summary>

| 字段 | 说明 |
| --- | --- |
| `name` | 桌宠的名字，默认「溟月」；`chat.persona` 里的 `{name}` 会替换成它 |
| `size` | 桌宠宽度（px，200~800，默认 400），高度按比例；走路距离也跟着缩放 |
| `extraPets` | 额外小桌宠的数量 |
| `clickSound` / `clickVolume` | 点击音效开关与音量（0~1，默认 0.5） |
| `alwaysOnTop` | 是否置顶（默认 `true`） |
| `usage` | 额度气泡：`manual` 只在选「顯示額度」时显示，`always` 常驻 |
| `balanceEvery` | 额度没换档时每隔几秒重播额度动画；`0` 表示只在换档时播 |

</details>

<details>
<summary>自主活动</summary>

| 字段 | 说明 |
| --- | --- |
| `autonomous` | 是否自主活动；关闭后一直播放待机 |
| `rest` | 两次动作之间发呆的秒数，在 `min`~`max` 之间随机 |
| `weights` | `turn`、`move` 的相对权重，设 0 停用该类 |
| `turn` | 转身动画 |
| `moves.default` | 走路默认参数：`minDist`/`maxDist` 距离范围（px，以宽 400 为准）、`margin` 离屏幕边缘的距离、`leadSec`/`tailSec` 动画开头和结尾原地不动的秒数 |
| `moves.actions` | 走路动画，`clip` 是动画名，每个都能单独覆盖上面的参数 |
| `categories` | 动作分类：`id` 名称、`weight` 权重（和 `weights` 一起抽）、`actions` 动画列表、`noMirror` 面向右时不播（给含文字的动画用） |

</details>

<details>
<summary>动画与台词</summary>

| 字段 | 说明 |
| --- | --- |
| `states` | agent 状态动画：`working`、`waiting` 有多段时轮播，`done`、`failed` 播一次 |
| `stateLines` | agent 换状态时的台词，`working`、`waiting`、`done`、`failed` 各列几句随机挑；空的就不说话 |
| `sleep` | 睡觉动画：`start` 入睡、`loop` 循环、`end` 起床，各可列多段随机挑；`loop` 设成 `[]` 则右键没有睡觉 |
| `clicks` | 点击反应动画，设成 `[]` 则点击不反应 |
| `impacts` | 撞得太重落地时播放的动画，设成 `[]` 则不播 |
| `balance` | 额度动画，按已用百分比由低到高排列；最后一段只在 100% 时播，其余平均分档（6 段时每 20% 一档）；设成 `[]` 则不播 |

</details>

<details>
<summary>甩抛物理（<code>physics</code>）</summary>

| 字段 | 说明 |
| --- | --- |
| `throw` | 松开时有速度就甩出去；关闭则放哪停哪 |
| `gravity` | 重力（px/s²） |
| `restitution` | 撞边反弹保留的速度比例（0~1） |
| `groundFriction` | 落地后的摩擦，越大停得越快 |
| `ceilingBounce` | 撞到屏幕上缘是否反弹 |
| `throwPower` | 甩出速度倍率 |
| `squash` | 撞击时压扁回弹 |

</details>

<details>
<summary>对话（<code>chat</code>）</summary>

| 字段 | 说明 |
| --- | --- |
| `backend` | `cli` 用 `command` 调用模型，`api` 用 `api` |
| `command` | 调用模型的命令 |
| `api` | OpenAI 格式 API 的 `url`、`key`、`model` |
| `persona` | 人设 |
| `murmur` | 是否自动碎碎念 |
| `murmurMin` / `murmurMax` | 自动碎碎念的间隔（分钟） |
| `history` | 带给模型的最近对话轮数；`0` 不带 |
| `stickers` / `stickerLimit` | 是否配图，以及每则最多几张 |
| `speak` | 念出对话回复与手动碎碎念 |
| `speakMurmur` | 自动碎碎念也念 |
| `speakStates` | 念出工作状态台词 |
| `voice` / `volume` | Edge 语音音色（例如 `zh-CN-XiaoyiNeural`，空的为晓伊）与音量（0~1） |
| `talks` | 说话时随机播放的动画 |
| `font` / `fontSize` | 聊天窗口的字体与字号 |

</details>

## 自定义动画

内置 115 段动画，放在 `pet/clips/<名称>.webp`，文件名沿用 dsh-pet。

在 `%APPDATA%\Pets\clips\` 放同名的动态 WebP、APNG（`.png`）或 GIF，就会覆盖内置素材；放新文件名的文件，再到配置文件里引用即可。

- 内置素材是 600×356，会按桌宠大小缩放。自制素材请用同样比例，角色站在正中央、脚靠近底部，默认面向左。
- 待机、被拖动、下雪固定使用 `待机呼吸休闲`、`被鼠标拖拽悬空反馈`、`堆雪人`，想换就放同名文件。

## 开发

### 环境变量

| 变量 | 用途 | 默认 |
| --- | --- | --- |
| `PETS_ADDR` | 桌宠监听的地址 | `127.0.0.1:47321` |
| `PETS_URL` | 插件发送状态的地址 | 对应上面的地址 |
| `PETS_EXE` | 插件要启动的 exe | `plugin` 旁边的 `pet\pets.exe` |

### 不经 Paseo 测试

直接向桌宠发送状态：

```powershell
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:47321/state -ContentType application/json -Body '{"state":"working"}'
```

`state` 可以是 `idle`、`working`、`waiting`、`done`、`failed`。

### 测试

```powershell
cd pet;    go test .
cd plugin; npm run typecheck
```

## 已知限制

- 插件只跟踪它启动之后的事件。插件重新加载时已经在跑的 agent，要等它下一轮才会出现。
- 115 段动画以原尺寸动态 WebP 内嵌，exe 约 376 MB。600 px 宽以内很清晰，再放大会开始变糊。
- 只支持 Windows。

## 许可

### 代码

[MIT 许可](LICENSE)，Copyright (c) 2026 Kaze。部分代码参考 [dsh-pet](https://github.com/PC2005-cloud/dsh-pet)（MIT，Copyright (c) 2026 PC2005-cloud）。

### 角色、动画与音效

`pet/clips/` 的动画由 dsh-pet（commit `d789e63`）的 WebM 裁切、缩放后转成动态 WebP。`吃饭·碗饭`、`是啊，吃什么` 因 Go 内嵌文件名的限制，改名为 `吃饭-碗饭`、`是啊,吃什么`。

`pet/sounds/click.wav` 是 dsh-pet 同一版本的 `assets/sound/click-duck.wav`，未经修改。

这些素材采用 CC BY-NC-SA 4.0，**禁止商用**，衍生素材须以相同许可分享：

> Character/animation/sound assets © PC2005-cloud (dsh-pet, https://github.com/PC2005-cloud/dsh-pet),
> licensed CC BY-NC-SA 4.0. Original character "溟月" by @上善无形
> (https://space.bilibili.com/4456176); DeepSeek maid-whale design by @ZipZipPipe
> (https://space.bilibili.com/4168597). Non-commercial only; derivative assets must be
> shared under the same license.

### 字体

`pet/fonts/jf-openhuninn-2.1.ttf` 是 [jf open 粉圆](https://github.com/justfont/open-huninn-font) 2.1，由 justfont 发布，采用 [SIL Open Font License 1.1](pet/fonts/OFL-jf-openhuninn.txt)（汉字部分源自 Kosugi Maru，Apache-2.0），未经修改。字体不属于本项目的 MIT 许可，分发时请保留 OFL 许可文件。
