# Paseo Pets

**English** | [简体中文](README.zh-CN.md) | [繁體中文](README.md)

A desktop pet that lives on your Windows desktop and changes its animation with the state of your [Paseo](https://paseo.sh) agents: she gets busy while an agent runs, calls you when it waits for your confirmation, and reports back when it finishes.

She also works on her own without Paseo: she walks around, can be dragged and thrown, murmurs to herself, chats with you and reads her replies aloud.

The pet is written in Go with [MyGo](https://mygo.run). It is a native window, with no Electron and no webview.

> The pet's own menus, settings and lines are in Traditional Chinese. The Paseo plugin's labels follow Paseo's language (English, Simplified Chinese or Traditional Chinese).

## What's inside

| Folder | Contents |
| --- | --- |
| `pet/` | The pet itself (`pets.exe`). It receives state on `127.0.0.1:47321` |
| `plugin/` | The Paseo plugin. It sends agent state and provider usage to the pet and adds a **Launch pet** command |

## Quick start

You need Windows 10/11 and Go 1.27.4 or later. To connect to Paseo you also need Paseo 0.20.3 or later and Node.js.

```powershell
# 1. Build and start the pet
cd pet
go build -ldflags "-H windowsgui -X runtime.godebugDefault=asyncpreemptoff=1" -o pets.exe .
.\pets.exe

# 2. Install the Paseo plugin (once)
cd ..\plugin
npm install
paseo plugin install .
```

The plugin is also listed in the Paseo plugin marketplace as **Paseo Pets**. The marketplace installs only the plugin, so you still build `pets.exe` yourself and point the `PETS_EXE` environment variable at it.

Once the plugin is installed, choose **Launch pet** at the bottom of the Paseo sidebar or in the Ctrl+K command palette. A pet that is already running is not started again.

> `asyncpreemptoff=1` in the build flags turns off Go's preemption method that rewrites thread registers. Without it, Kaspersky may flag the exe as an exploit (PDM:Exploit) and delete it.

## Using it with Paseo

### States and animations

| State | What the pet does |
| --- | --- |
| `working` | Cycles through thinking, busy and filing animations |
| `waiting` | Plays the waiting animation to remind you to come back |
| `done` / `failed` | Plays a done or failed animation once, then goes idle |
| `idle` | Moves around on her own or rests |

When several agents are active, the main pet picks what to play in this order: waiting for confirmation > working > the latest done or failed > idle. If no state arrives for 90 seconds, she goes back to idle.

### A small pet for each agent

Creating a conversation does not add a pet. When a Paseo agent starts working or waits for confirmation, a 300 px small pet appears at the bottom of the screen and shows that agent's state. Background agents get no pet.

While Paseo reports subagents running inside a conversation, each subagent gets its own small pet and the parent conversation steps aside. Three subagents working at once means three working pets. If the parent needs your confirmation, its pet appears as well. Once all subagents finish, the pet follows the parent's state again.

After a run, the small pet stays for 10 seconds when it is done and 30 seconds when it failed. It closes right away when the agent is cancelled or archived. If work or a confirmation request starts during the countdown, the countdown is cancelled. A pet that closed by itself appears again on the next run. A small pet also closes when no update arrives for 90 seconds.

If you close an agent's small pet yourself, it stays closed for the rest of the session until that agent is archived. The main pet and pets you add from the right-click menu never close by themselves.

### State lines

When an agent starts working, needs confirmation, finishes or fails, a line pops up above its small pet (for example "收到！開始幫主人處理囉", "Got it! On it, master"). When several agents change state at the same time, the main pet reads only the most important line (waiting > failed > done > working).

You can change the lines in `stateLines` in the config file, and turn off reading them aloud with 「念出工作狀態台詞」 (Read state lines aloud) in 「對話設定…」 (Chat settings…).

## How to play

### Mouse

- **Drag**: move her where you like. The position is remembered next time.
- **Throw**: drag and release quickly. She flies off, falls with gravity, bounces and squashes against the screen edges. A hard hit makes her dizzy.
- **Click**: plays a sound and a random reaction, then returns to what she was doing. A click wakes her up if she is asleep.

Touch screens work too.

### Right-click menu

Menu labels are in Traditional Chinese; English is given in parentheses.

| Item | What it does |
| --- | --- |
| 新增桌寵／關閉這隻／關閉所有小桌寵 (Add pet / Close this one / Close all small pets) | Adds a free-roaming small pet, or closes small pets. The count is remembered across restarts |
| 顯示額度 (Show usage) | Shows each account's usage above her head and plays a usage animation. See [Usage](#usage) |
| 查詢天氣 (Weather) | Shows the current weather, today's high and low, and the chance of rain |
| 碎碎念／對話… (Murmur / Chat…) | Says something, or opens the chat window. See [Murmurs and chat](#murmurs-and-chat) |
| 睡覺／叫醒 (Sleep / Wake up) | Falls asleep → sleeps in a loop → wakes up. While asleep she neither moves on her own nor murmurs |
| 取名… (Name…) | Renames the pet (default 「溟月」) |
| 自主活動、自主活動頻率… (Roam, Roaming frequency…) | Turns roaming on or off, or adjusts how often and how far she walks |
| 對話設定… (Chat settings…) | Model, persona, murmurs, speech, stickers |
| 大小 (Size) | Small 300 / medium 400 / large 500 / extra large 600 px wide. Her feet stay in place |
| 甩拋、自動碎碎念、念出來、點擊音效、常駐顯示額度 (Throwing, Auto murmur, Read aloud, Click sound, Always show usage) | Toggles for each feature |
| 置頂 (Always on top) | Keeps all pets and speech bubbles on top |
| 隱藏桌寵（從托盤叫回） (Hide pets, restore from tray) | Hides all pets. Bring them back from the system tray |
| 重新載入設定 (Reload settings) | Reads `config.json` again |
| 退出 (Quit) | Closes the pet |

### System tray

A blue round face icon sits at the bottom right of the taskbar. Windows hides it under `^` by default; you can drag it onto the taskbar to keep it visible.

- **Left click**: shows or hides all pets. Small pets opened while hidden stay hidden. Showing them again does not steal focus.
- **Right click**: 「顯示桌寵」 (Show pets) and 「置頂」 (Always on top) checkboxes, and 「退出」 (Quit).

## What she does on her own

### Roaming

When idle she first spaces out for a while (10–30 seconds by default), then picks an action by weight: turning around, walking, or a small gesture, play, eating, seasonal or text animation.

She walks horizontally, vertically or diagonally at random, shortens the walk when she reaches the edge of the screen's work area, and stops when dragged or when an agent starts working.

In 「自主活動頻率…」 (Roaming frequency…) you can adjust the idle time, the weight of each kind of action and the distance of each kind of walk. The window shows live how much of her time goes to walking and how often she walks on average. **儲存** (Save) applies the change immediately.

### Usage

The plugin reads each account's usage from Paseo, at most every 5 minutes and after each agent turn. The plugin only gets a Paseo connection after the first agent run; until then the bubble shows a hint.

- **Usage bubble**: for example `Claude 5h 26% wk 5%`, shown in green, yellow or red by usage. By default it appears only when you choose 「顯示額度」 (Show usage); it can also stay on.
- **Usage animations**: the highest used percentage across all accounts is split into tiers, from an overflowing money bag, to business as usual, frowning while counting coins, running low, and broke. An animation plays when the tier changes, and otherwise as a reminder every 30 minutes. If she is busy, it waits until she is free.

### Weather

She roughly locates you by your public IP and looks up the weather through [ipwho.is](https://ipwho.is) and [Open-Meteo](https://open-meteo.com), with no API key. Lookups within 30 minutes reuse the last result. When it snows, she builds a snowman when idle.

### Murmurs and chat

- **Model**: by default she uses the Claude Code CLI signed in on this machine (Haiku). In 「對話設定…」 (Chat settings…) you can switch to any OpenAI-compatible (`/chat/completions`) API, such as OpenAI, DeepSeek, OpenRouter or a local Ollama. Fill in the URL, API key and model, then press 「測試連線」 (Test connection).
- **What the model sees**: what you just said, the last few turns, the local time, and a weather summary based on your IP location.
- **Auto murmurs**: by default she says something every 20–40 minutes. You can turn it off from the right-click menu.
- **Speech**: chat replies and manual murmurs are read aloud by default with Microsoft Edge's online neural voices (default voice 「曉伊」, Xiaoyi). The bubble stays until she finishes speaking, and each reply has a 「朗讀」 (Read aloud) button.
- **Chat window**: you can change the font (built-in jf open huninn, Microsoft YaHei, KaiTi, SimSun, Comic Sans or the system default) and font size; the choice is remembered. The last 1,000 messages are kept in `%APPDATA%\Pets\chat.json`.
- **Stickers**: put PNG, JPEG or GIF files in `%APPDATA%\Pets\stickers\` and she picks images for her replies, showing them above her head with the text below. You can turn this on or off in 「對話設定…」 (Chat settings…), with 1–6 images per reply (1 by default) and no repeats within a reply.
  - **Category folders**: each first-level folder under `stickers\` is a category (for example `stickers\happy\`). The model picks a category and she draws a random image from it; deeper subfolders count toward the same category. Images directly in `stickers\` are picked by file name. Folders whose names start with `.` are skipped.
  - The prompt lists at most 60 categories and files. With more, a random batch is drawn for each chat, so every image gets a chance.

## Privacy

The pet sends the following to outside services. Turn off the matching feature if you don't want that:

| What is sent | Where | When |
| --- | --- | --- |
| Your public IP | ipwho.is, Open-Meteo | Weather lookups, and the weather summary for murmurs and chat |
| Your message, recent turns, time, weather summary | The model you configured (Claude Code CLI or API) | Chat and murmurs |
| Text to be read aloud | Microsoft Edge speech service | When speech is on |

The API key is stored in plain text in `chat.api` in `config.json`. Don't share the config file.

## Settings

The config file is `%APPDATA%\Pets\config.json`, created on first run. Most items can be changed from the right-click menu. After editing the file by hand, choose 「重新載入設定」 (Reload settings) from the right-click menu. Old config files (with English animation names) are converted to the new animation list automatically; other settings are kept.

<details>
<summary>General</summary>

| Field | Description |
| --- | --- |
| `name` | The pet's name, 「溟月」 by default. `{name}` in `chat.persona` is replaced with it |
| `size` | Pet width (px, 200–800, default 400). Height follows the aspect ratio, and walking distances scale too |
| `extraPets` | Number of extra small pets |
| `clickSound` / `clickVolume` | Click sound on/off and volume (0–1, default 0.5) |
| `alwaysOnTop` | Keep pets on top (default `true`) |
| `usage` | Usage bubble: `manual` shows only after 「顯示額度」 (Show usage); `always` keeps it on |
| `balanceEvery` | Seconds between replays of the usage animation when the tier hasn't changed; `0` plays only on tier changes |

</details>

<details>
<summary>Roaming</summary>

| Field | Description |
| --- | --- |
| `autonomous` | Whether she roams on her own; when off she always plays the rest animation |
| `rest` | Seconds of idling between actions, random between `min` and `max` |
| `weights` | Relative weights of `turn` and `move`; set 0 to disable that kind |
| `turn` | Turn-around animation |
| `moves.default` | Default walking parameters: `minDist`/`maxDist` distance range (px, for a width of 400), `margin` distance from the screen edge, `leadSec`/`tailSec` seconds at the start and end of the animation where she stands still |
| `moves.actions` | Walking animations. `clip` is the animation name; each can override the parameters above |
| `categories` | Action categories: `id` name, `weight` weight (drawn together with `weights`), `actions` animation list, `noMirror` skip while facing right (for animations with text) |

</details>

<details>
<summary>Animations and lines</summary>

| Field | Description |
| --- | --- |
| `states` | Agent state animations: `working` and `waiting` rotate through several clips; `done` and `failed` play once |
| `stateLines` | Lines spoken when an agent changes state. List a few for each of `working`, `waiting`, `done` and `failed`; one is picked at random. Empty means silent |
| `sleep` | Sleep animations: `start` falling asleep, `loop` sleeping, `end` waking up. Each can list several clips to pick from at random. Set `loop` to `[]` to remove sleep from the menu |
| `clicks` | Click reactions. Set to `[]` for no reaction |
| `impacts` | Animations played after a hard landing. Set to `[]` to skip |
| `balance` | Usage animations, ordered from low to high usage. The last one plays only at 100%; the rest split the range evenly (20% per tier with 6 clips). Set to `[]` to skip |

</details>

<details>
<summary>Throwing physics (<code>physics</code>)</summary>

| Field | Description |
| --- | --- |
| `throw` | Releasing with speed throws her; when off she stays where dropped |
| `gravity` | Gravity (px/s²) |
| `restitution` | Share of speed kept when bouncing off an edge (0–1) |
| `groundFriction` | Friction after landing; higher stops sooner |
| `ceilingBounce` | Whether she bounces off the top of the screen |
| `throwPower` | Throw speed multiplier |
| `squash` | Squash and stretch on impact |

</details>

<details>
<summary>Chat (<code>chat</code>)</summary>

| Field | Description |
| --- | --- |
| `backend` | `cli` calls the model with `command`; `api` uses `api` |
| `command` | Command used to call the model |
| `api` | `url`, `key` and `model` of an OpenAI-compatible API |
| `persona` | Persona |
| `murmur` | Auto murmurs on/off |
| `murmurMin` / `murmurMax` | Auto murmur interval (minutes) |
| `history` | Number of recent turns sent to the model; `0` sends none |
| `stickers` / `stickerLimit` | Stickers on/off and the most images per reply |
| `speak` | Read chat replies and manual murmurs aloud |
| `speakMurmur` | Read auto murmurs aloud too |
| `speakStates` | Read state lines aloud |
| `voice` / `volume` | Edge voice (for example `zh-CN-XiaoyiNeural`; empty means Xiaoyi) and volume (0–1) |
| `talks` | Animations played at random while she talks |
| `font` / `fontSize` | Chat window font and size |

</details>

## Custom animations

The pet has 115 built-in animations in `pet/clips/<name>.webp`, using dsh-pet's file names.

Put an animated WebP, APNG (`.png`) or GIF with the same name in `%APPDATA%\Pets\clips\` to replace a built-in one. Files with new names can be referenced from the config file.

- Built-in clips are 600×356 and scale with the pet size. Use the same ratio for your own clips, with the character centered, feet near the bottom, facing left by default.
- Resting, being dragged and snow always use `待机呼吸休闲`, `被鼠标拖拽悬空反馈` and `堆雪人`. Add files with those names to replace them.

## Development

### Environment variables

| Variable | Purpose | Default |
| --- | --- | --- |
| `PETS_ADDR` | Address the pet listens on | `127.0.0.1:47321` |
| `PETS_URL` | URL the plugin posts state to | Matches the address above |
| `PETS_EXE` | Exe the plugin launches | `pet\pets.exe` beside `plugin` |

### Testing without Paseo

Post a state straight to the pet:

```powershell
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:47321/state -ContentType application/json -Body '{"state":"working"}'
```

`state` can be `idle`, `working`, `waiting`, `done` or `failed`.

### Tests

```powershell
cd pet;    go test .
cd plugin; npm run typecheck
```

## Known limitations

- The plugin tracks only events after it starts. Agents that were already running when the plugin reloaded appear after their next turn.
- The 115 animations are embedded as full-size animated WebP, so the exe is about 376 MB. They look sharp up to 600 px wide and start to blur beyond that.
- Windows only.

## License

### Code

[MIT License](LICENSE), Copyright (c) 2026 Kaze. Parts of the code are based on [dsh-pet](https://github.com/PC2005-cloud/dsh-pet) (MIT, Copyright (c) 2026 PC2005-cloud).

### Character, animations and sound

The animations in `pet/clips/` were cropped and scaled from dsh-pet's WebM files (commit `d789e63`) and converted to animated WebP. `吃饭·碗饭` and `是啊，吃什么` were renamed `吃饭-碗饭` and `是啊,吃什么` because of Go's embedded file name rules.

`pet/sounds/click.wav` is `assets/sound/click-duck.wav` from the same dsh-pet commit, unmodified.

These assets are licensed CC BY-NC-SA 4.0. **Commercial use is not allowed**, and derivative assets must be shared under the same license:

> Character/animation/sound assets © PC2005-cloud (dsh-pet, https://github.com/PC2005-cloud/dsh-pet),
> licensed CC BY-NC-SA 4.0. Original character "溟月" by @上善无形
> (https://space.bilibili.com/4456176); DeepSeek maid-whale design by @ZipZipPipe
> (https://space.bilibili.com/4168597). Non-commercial only; derivative assets must be
> shared under the same license.

### Font

`pet/fonts/jf-openhuninn-2.1.ttf` is [jf open huninn](https://github.com/justfont/open-huninn-font) 2.1, published by justfont under the [SIL Open Font License 1.1](pet/fonts/OFL-jf-openhuninn.txt) (Hanzi derived from Kosugi Maru, Apache-2.0), unmodified. The font is not covered by this project's MIT license; keep the OFL file when redistributing it.
