# Paseo Pets

[English](README.en.md) | [简体中文](README.zh-CN.md) | **繁體中文**

一隻住在 Windows 桌面上的桌寵，會跟著 [Paseo](https://paseo.sh) agent 的工作狀態換動畫：agent 在跑時她在忙，等你確認時她會叫你，跑完了她會回報。

不接 Paseo 也能單獨養：會自己走來走去、可以拖、可以甩、會碎碎念、能聊天，也會念出來。

桌寵本體用 Go + [MyGo](https://mygo.run) 寫成，是原生視窗，不用 Electron 也沒有 webview。

## 專案組成

| 目錄 | 內容 |
| --- | --- |
| `pet/` | 桌寵本體（`pets.exe`），在 `127.0.0.1:47321` 接收狀態 |
| `plugin/` | Paseo 插件，把 agent 狀態和額度送給桌寵，並提供「啟動桌寵」指令 |

## 快速開始

需要 Windows 10/11、Go 1.27.4 以上；要接 Paseo 的話，另外需要 Paseo 0.20.3 以上和 Node.js。

```powershell
# 1. 編譯並啟動桌寵
cd pet
go build -ldflags "-H windowsgui -X runtime.godebugDefault=asyncpreemptoff=1" -o pets.exe .
.\pets.exe

# 2. 安裝 Paseo 插件（只需一次）
cd ..\plugin
npm install
paseo plugin install .
```

插件也已上架 Paseo 插件市場，名稱是 **Paseo Pets**。市場只會安裝插件，`pets.exe` 仍要自己編譯，並用環境變數 `PETS_EXE` 指向它。

裝好插件後，從 Paseo 側邊欄底部或 Ctrl+K 指令面板選「啟動桌寵」即可；桌寵已經開著時不會重開。

> 編譯參數裡的 `asyncpreemptoff=1` 會關掉 Go 改寫執行緒暫存器的搶佔方式，避免卡巴斯基把 exe 誤判成漏洞攻擊（PDM:Exploit）而刪掉。

## 跟 Paseo 一起用

### 狀態與動畫

| 狀態 | 桌寵會做什麼 |
| --- | --- |
| `working` | 輪流播思考、忙碌、歸檔 |
| `waiting` | 播等待確認，提醒你回去看 |
| `done` / `failed` | 播一次完成或失敗，再回到閒置 |
| `idle` | 自主活動或待機 |

同時有多個 agent 時，主桌寵依「等待確認 > 工作 > 最近一輪的完成或失敗 > 閒置」決定要播什麼。90 秒沒收到任何狀態，也會回到閒置。

### 每個 agent 一隻小桌寵

建立對話時不會新增小桌寵。Paseo agent 開始工作或等待確認時，螢幕底部會出現一隻 300 px 的小桌寵，顯示該 agent 的狀態。背景 agent 不會出現。

Paseo 回報對話內的子代理正在執行時，每個子代理各有一隻小桌寵，主對話暫時讓位。三個子代理同時工作就有三隻工作中的小桌寵。主對話需要確認時會另外出現，子代理全數結束後則依主對話的狀態顯示。

工作完成後小桌寵會留 10 秒，失敗後留 30 秒，取消或歸檔時立即關閉。倒數中又開始工作或等待確認，會取消倒數。自動關閉後，下次工作會再出現。連續 90 秒沒收到同步也會自動關閉。

手動關掉的 agent 小桌寵在本次執行期間會保持關閉，直到該 agent 歸檔。主桌寵和右鍵手動新增的桌寵不受自動關閉影響。

### 狀態台詞

agent 開始工作、需要確認、完成或失敗時，對應的小桌寵頭上會冒出一句台詞（例如「收到！開始幫主人處理囉」）。同一時間有好幾個 agent 換狀態時，主桌寵只念最重要的那一句（等待確認 > 失敗 > 完成 > 工作）。

台詞可以在設定檔的 `stateLines` 改；朗讀可以在「對話設定…」的「念出工作狀態台詞」關掉。

## 怎麼玩

### 滑鼠

- **拖曳**：移到想要的位置，下次開啟會記住。
- **甩拋**：拖著快速放開，角色會被甩出去，受重力落下、撞到螢幕邊緣會反彈並壓扁；撞得太重會頭暈。
- **點擊**：播音效和一段隨機反應動畫，播完回到原本的狀態；睡著時點一下會叫醒。

觸控螢幕也能用。

### 右鍵選單

| 項目 | 作用 |
| --- | --- |
| 新增桌寵／關閉這隻／關閉所有小桌寵 | 多加一隻自由活動的小桌寵，或把小桌寵關掉；數量會記住，重開後恢復 |
| 顯示額度 | 頭頂顯示各帳號額度並播額度動畫，見〈額度〉 |
| 查詢天氣 | 顯示目前天氣、今天高低溫和降雨機率 |
| 碎碎念／對話… | 說一句話，或打開聊天視窗，見〈碎碎念與對話〉 |
| 睡覺／叫醒 | 入睡 → 循環睡覺 → 起床；睡著時不會自主活動，也不碎碎念 |
| 取名… | 改桌寵的名字（預設「溟月」） |
| 自主活動、自主活動頻率… | 開關自主活動，或調整頻率和走路距離 |
| 對話設定… | 模型、人設、碎碎念、朗讀、配圖 |
| 大小 | 小 300／中 400／大 500／特大 600 px 寬，腳的位置不變 |
| 甩拋、自動碎碎念、念出來、點擊音效、常駐顯示額度 | 各功能的開關 |
| 置頂 | 所有桌寵與對話泡泡是否置頂 |
| 隱藏桌寵（從托盤叫回） | 收起所有桌寵，之後從系統托盤叫回來 |
| 重新載入設定 | 重新讀取 `config.json` |
| 退出 | 關閉桌寵 |

### 系統托盤

工作列右下角有一個藍色圓臉圖示。Windows 預設會把它收在 `^` 裡，可以拖到工作列上常駐。

- **左鍵**：顯示／隱藏所有桌寵。隱藏期間新開的小桌寵也保持隱藏；重新顯示時不會搶走焦點。
- **右鍵**：「顯示桌寵」、「置頂」兩個勾選項，以及「退出」。

## 她自己會做的事

### 自主活動

閒著的時候會先發呆一陣子（預設 10~30 秒），再依權重抽一個動作：轉身、走路，或播小動作、玩耍、吃東西、應景、文字等動畫。

走路會隨機選水平、垂直或斜向，碰到螢幕工作區的邊界會自動縮短路程；被拖曳或 agent 開始工作時會停下來。

「自主活動頻率…」可以調發呆秒數、各類動作的比重和每種走路的距離，畫面會即時算出走路大約佔多少比例、平均幾分鐘走一次，按「儲存」立刻生效。

### 額度

插件會從 Paseo 讀取各帳號的用量，每 5 分鐘最多一次，agent 跑完一輪後也會更新。插件要等第一次有 agent 跑過才拿得到 Paseo 連線，在那之前泡泡會顯示提示。

- **額度泡泡**：例如 `Claude 5h 26% wk 5%`，依用量顯示綠、黃、紅。預設只在選「顯示額度」時出現，也能設成常駐。
- **額度動畫**：取所有帳號裡用量最高的百分比分檔，從錢袋滿溢、如常、皺眉數錢、告急到分文不剩。換檔時播一次，沒換檔就每 30 分鐘提醒一次；角色在忙的話會等閒下來再播。

### 天氣

用出口 IP 粗略定位，透過 [ipwho.is](https://ipwho.is) 和 [Open-Meteo](https://open-meteo.com) 查詢，不需要 API key；30 分鐘內重查會沿用上次的結果。下雪時，角色閒著就會去堆雪人。

### 碎碎念與對話

- **模型**：預設用本機已登入的 Claude Code CLI（Haiku）。也可以在「對話設定…」改用任何 OpenAI 格式（`/chat/completions`）的 API，例如 OpenAI、DeepSeek、OpenRouter 或本機 Ollama；填好網址、API Key 和模型後可以按「測試連線」。
- **模型看得到什麼**：你這次說的話、最近幾輪對話、當地時間，以及依 IP 粗定位的天氣摘要。
- **自動碎碎念**：預設每 20~40 分鐘隨機說一句，右鍵可以關掉。
- **朗讀**：對話回覆和手動碎碎念預設會念出來，用的是微軟 Edge 線上神經語音（預設音色「曉伊」）。泡泡會等念完才收起，每則回覆旁也有「朗讀」按鈕。
- **聊天視窗**：可以換字體（內建粉圓體、微軟雅黑、楷體、宋體、Comic Sans、系統預設）和字體大小，設定會記住。最近 1,000 則訊息存在 `%APPDATA%\Pets\chat.json`。
- **配圖**：把 PNG、JPEG 或 GIF 放進 `%APPDATA%\Pets\stickers\`，桌寵就會替回覆挑圖，頭頂先顯示圖片、下方接文字。可以在「對話設定…」開關，每則最多 1~6 張（預設 1 張），同一則不會重複。
  - **分類資料夾**：`stickers\` 底下的第一層子資料夾是一個分類（例如 `stickers\開心\`），模型挑分類後從裡面隨機抽一張，更深的子資料夾也算在同一分類。直接放在 `stickers\` 的圖則用檔名挑。名稱以 `.` 開頭的資料夾會略過。
  - 提示裡最多列 60 個分類和圖檔，超過時每次對話隨機抽一批，所有圖都有機會被選到。

## 隱私

桌寵會把下列資料送到外部服務，不想要的話可以把對應功能關掉：

| 送出的內容 | 送到哪裡 | 什麼時候 |
| --- | --- | --- |
| 你的出口 IP | ipwho.is、Open-Meteo | 查天氣、碎碎念或對話時取天氣摘要 |
| 對話內容、最近幾輪紀錄、時間、天氣摘要 | 你設定的模型（Claude Code CLI 或 API） | 對話、碎碎念 |
| 要念出來的文字 | 微軟 Edge 語音服務 | 開啟朗讀時 |

API Key 以明碼存在 `config.json` 的 `chat.api`，請別把設定檔分享出去。

## 設定

設定檔在 `%APPDATA%\Pets\config.json`，第一次執行時自動產生。大部分項目都能從右鍵選單改；直接編輯檔案後，請按右鍵「重新載入設定」。舊版設定檔（英文動畫名）會自動換成新的動畫清單，其他設定保留。

<details>
<summary>一般</summary>

| 欄位 | 說明 |
| --- | --- |
| `name` | 桌寵的名字，預設「溟月」；`chat.persona` 裡的 `{name}` 會換成它 |
| `size` | 桌寵寬度（px，200~800，預設 400），高度依比例；走路距離也跟著縮放 |
| `extraPets` | 額外小桌寵的數量 |
| `clickSound` / `clickVolume` | 點擊音效開關與音量（0~1，預設 0.5） |
| `alwaysOnTop` | 是否置頂（預設 `true`） |
| `usage` | 額度泡泡：`manual` 只在選「顯示額度」時顯示，`always` 常駐 |
| `balanceEvery` | 額度沒換檔時每隔幾秒重播額度動畫；`0` 表示只在換檔時播 |

</details>

<details>
<summary>自主活動</summary>

| 欄位 | 說明 |
| --- | --- |
| `autonomous` | 是否自主活動；關閉後一直播待機 |
| `rest` | 兩次動作之間發呆的秒數，在 `min`~`max` 之間隨機 |
| `weights` | `turn`、`move` 的相對權重，設 0 停用該類 |
| `turn` | 轉身動畫 |
| `moves.default` | 走路預設參數：`minDist`/`maxDist` 距離範圍（px，以寬 400 為準）、`margin` 離螢幕邊緣的距離、`leadSec`/`tailSec` 動畫開頭和結尾原地不動的秒數 |
| `moves.actions` | 走路動畫，`clip` 是動畫名，每個都能個別覆寫上面的參數 |
| `categories` | 動作分類：`id` 名稱、`weight` 權重（和 `weights` 一起抽）、`actions` 動畫清單、`noMirror` 面向右時不播（給含文字的動畫用） |

</details>

<details>
<summary>動畫與台詞</summary>

| 欄位 | 說明 |
| --- | --- |
| `states` | agent 狀態動畫：`working`、`waiting` 有多段時輪播，`done`、`failed` 播一次 |
| `stateLines` | agent 換狀態時的台詞，`working`、`waiting`、`done`、`failed` 各列幾句隨機挑；空的就不說話 |
| `sleep` | 睡覺動畫：`start` 入睡、`loop` 循環、`end` 起床，各可列多段隨機挑；`loop` 設成 `[]` 則右鍵沒有睡覺 |
| `clicks` | 點擊反應動畫，設成 `[]` 則點擊不反應 |
| `impacts` | 撞得太重落地時播的動畫，設成 `[]` 則不播 |
| `balance` | 額度動畫，依已用百分比由低到高排列；最後一段只在 100% 時播，其餘平均分檔（6 段時每 20% 一檔）；設成 `[]` 則不播 |

</details>

<details>
<summary>甩拋物理（<code>physics</code>）</summary>

| 欄位 | 說明 |
| --- | --- |
| `throw` | 放開時有速度就甩出去；關閉則放哪停哪 |
| `gravity` | 重力（px/s²） |
| `restitution` | 撞邊反彈保留的速度比例（0~1） |
| `groundFriction` | 落地後的摩擦，越大停得越快 |
| `ceilingBounce` | 撞到螢幕上緣是否反彈 |
| `throwPower` | 甩出速度倍率 |
| `squash` | 撞擊時壓扁回彈 |

</details>

<details>
<summary>對話（<code>chat</code>）</summary>

| 欄位 | 說明 |
| --- | --- |
| `backend` | `cli` 用 `command` 呼叫模型，`api` 用 `api` |
| `command` | 呼叫模型的命令 |
| `api` | OpenAI 格式 API 的 `url`、`key`、`model` |
| `persona` | 人設 |
| `murmur` | 是否自動碎碎念 |
| `murmurMin` / `murmurMax` | 自動碎碎念的間隔（分鐘） |
| `history` | 帶給模型的最近對話輪數；`0` 不帶 |
| `stickers` / `stickerLimit` | 是否配圖，以及每則最多幾張 |
| `speak` | 念出對話回覆與手動碎碎念 |
| `speakMurmur` | 自動碎碎念也念 |
| `speakStates` | 念出工作狀態台詞 |
| `voice` / `volume` | Edge 語音音色（例如 `zh-CN-XiaoyiNeural`，空的為曉伊）與音量（0~1） |
| `talks` | 說話時隨機播的動畫 |
| `font` / `fontSize` | 聊天視窗的字體與大小 |

</details>

## 自訂動畫

內建 115 段動畫，放在 `pet/clips/<名稱>.webp`，檔名沿用 dsh-pet。

在 `%APPDATA%\Pets\clips\` 放同名的動態 WebP、APNG（`.png`）或 GIF，就會蓋過內建素材；放新檔名的檔案，再到設定檔裡引用即可。

- 內建素材是 600×356，會依桌寵大小縮放。自製素材請用同樣比例，角色站在正中央、腳靠近底部，預設面向左。
- 待機、被拖曳、下雪固定使用 `待机呼吸休闲`、`被鼠标拖拽悬空反馈`、`堆雪人`，想換就放同名檔案。

## 開發

### 環境變數

| 變數 | 用途 | 預設 |
| --- | --- | --- |
| `PETS_ADDR` | 桌寵監聽的位址 | `127.0.0.1:47321` |
| `PETS_URL` | 插件送狀態的網址 | 對應上面的位址 |
| `PETS_EXE` | 插件要啟動的 exe | `plugin` 旁邊的 `pet\pets.exe` |

### 不經 Paseo 測試

直接對桌寵送狀態：

```powershell
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:47321/state -ContentType application/json -Body '{"state":"working"}'
```

`state` 可以是 `idle`、`working`、`waiting`、`done`、`failed`。

### 測試

```powershell
cd pet;    go test .
cd plugin; npm run typecheck
```

## 已知限制

- 插件只追蹤它啟動之後的事件。插件重新載入時已經在跑的 agent，要等它下一輪才會出現。
- 115 段動畫以原尺寸動態 WebP 內嵌，exe 約 376 MB。600 px 寬以內很清楚，再放大會開始變糊。
- 只支援 Windows。

## 授權

### 程式碼

[MIT 授權](LICENSE)，Copyright (c) 2026 Kaze。部分程式碼參考 [dsh-pet](https://github.com/PC2005-cloud/dsh-pet)（MIT，Copyright (c) 2026 PC2005-cloud）。

### 角色、動畫與音效

`pet/clips/` 的動畫由 dsh-pet（commit `d789e63`）的 WebM 裁切、縮放後轉成動態 WebP。`吃饭·碗饭`、`是啊，吃什么` 因 Go 內嵌檔名的限制，改名為 `吃饭-碗饭`、`是啊,吃什么`。

`pet/sounds/click.wav` 是 dsh-pet 同一版本的 `assets/sound/click-duck.wav`，未經修改。

這些素材採 CC BY-NC-SA 4.0，**禁止商用**，衍生素材須以相同授權分享：

> Character/animation/sound assets © PC2005-cloud (dsh-pet, https://github.com/PC2005-cloud/dsh-pet),
> licensed CC BY-NC-SA 4.0. Original character "溟月" by @上善无形
> (https://space.bilibili.com/4456176); DeepSeek maid-whale design by @ZipZipPipe
> (https://space.bilibili.com/4168597). Non-commercial only; derivative assets must be
> shared under the same license.

### 字體

`pet/fonts/jf-openhuninn-2.1.ttf` 是 [jf open 粉圓](https://github.com/justfont/open-huninn-font) 2.1，由 justfont 發布，採 [SIL Open Font License 1.1](pet/fonts/OFL-jf-openhuninn.txt)（漢字部分源自 Kosugi Maru，Apache-2.0），未經修改。字體不屬於本專案的 MIT 授權，散布時請保留 OFL 授權檔。
