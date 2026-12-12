# Paseo Pets

Windows 原生桌寵，會跟著 Paseo agent 的狀態切換動畫。用 Go + [MyGo](https://mygo.run) 寫成，不用 Electron。

專案分兩部分：

| 目錄 | 內容 |
| --- | --- |
| `pet/` | 桌寵本體，在 `127.0.0.1:47321` 接收狀態 |
| `plugin/` | Paseo 插件，把 agent 狀態和額度送給桌寵，並提供「啟動桌寵」指令 |

## 安裝

```powershell
# 1. 編譯桌寵
cd pet
go build -ldflags "-H windowsgui -X runtime.godebugDefault=asyncpreemptoff=1" -o pets.exe .
.\pets.exe

# 2. 安裝插件（只需一次）
cd ..\plugin
npm install
paseo plugin install .
```

`asyncpreemptoff=1` 關掉 Go 改寫執行緒暫存器的搶佔方式，避免卡巴斯基把 exe 當成漏洞攻擊（PDM:Exploit）刪掉。

裝好插件後，可以從 Paseo 側邊欄底部或 Ctrl+K 指令面板選「啟動桌寵」。桌寵已經開著時不會重開。

### 環境變數

| 變數 | 用途 | 預設 |
| --- | --- | --- |
| `PETS_ADDR` | 桌寵監聽的位址 | `127.0.0.1:47321` |
| `PETS_URL` | 插件送狀態的網址 | 對應上面的位址 |
| `PETS_EXE` | 插件啟動的 exe | `plugin` 旁的 `pet\pets.exe` |

## 功能

### 跟著 agent 狀態變化

| 狀態 | 動畫 |
| --- | --- |
| `working` | 輪流播思考、忙碌、歸檔 |
| `waiting` | 等待確認 |
| `done` / `failed` | 播一次，再回到閒置 |
| `idle` | 自主活動或待機 |

有多個 agent 時，優先序是：等待確認 > 工作 > 最近一輪的完成或失敗 > 閒置。90 秒沒收到狀態也會回到閒置。

每個 Paseo agent（背景 agent 除外）會在螢幕底部多一隻 300 px 的小桌寵，只播自己那個 agent 的狀態，agent 歸檔後自動關閉。手動關掉某個 agent 的小桌寵後，在它歸檔之前都不會再開。

### 互動

- **拖曳**：移動位置，下次開啟會記住。
- **甩拋**：拖著快速放開會把角色甩出去，受重力落下、撞螢幕邊緣反彈並壓扁；撞得重時會播眩暈動畫。
- **點擊**：播音效和一段隨機反應動畫，播完回到原本的狀態。睡著時點一下會叫醒。
- 滑鼠和觸控螢幕都能用。

### 右鍵選單

| 項目 | 作用 |
| --- | --- |
| 新增桌寵／關閉這隻 | 多加一隻自由活動的小桌寵，或關掉目前這隻；數量存在 `extraPets`，重開會恢復 |
| 顯示額度 | 頭頂顯示各帳號額度並播額度動畫，見下方〈額度〉 |
| 查詢天氣 | 顯示目前天氣、今天高低溫和降雨機率 |
| 碎碎念／對話… | 說一句話，或開聊天視窗，見下方〈碎碎念與對話〉 |
| 睡覺／叫醒 | 入睡 → 循環睡覺 → 起床；睡著時不自主活動、不碎碎念 |
| 取名… | 改桌寵的名字 |
| 自主活動、自主活動頻率… | 開關自主活動，或調整頻率和走路距離 |
| 對話設定… | 模型、人設、碎碎念、朗讀、配圖 |
| 大小 | 小 300／中 400／大 500／特大 600 px 寬，腳的位置不變 |
| 甩拋、自動碎碎念、念出來、點擊音效、常駐顯示額度 | 開關 |
| 置頂 | 開關所有桌寵與對話泡泡置頂，會記住 |
| 隱藏桌寵（從托盤叫回） | 收起所有桌寵，從系統托盤再叫出來 |
| 重新載入設定 | 重新讀 `config.json` |
| 退出 | 關閉桌寵 |

### 系統托盤

工作列右下角有藍色圓臉圖示（Windows 預設收在 `^` 裡，可拖到工作列常駐）。

- **左鍵**：切換顯示／隱藏所有桌寵。隱藏期間新開的小桌寵也會保持隱藏；重新顯示不搶焦點。
- **右鍵**：「顯示桌寵」、「置頂」兩個勾選項與「退出」。

### 自主活動

閒置時先原地發呆一段時間（預設 10~30 秒），再依權重抽一個動作：轉身、走路，或播小動作、玩耍、吃什麼、時節、文字等動畫。

走路會隨機選水平、垂直或斜向，碰到目前螢幕工作區的邊界時會縮短路程。被拖曳或 agent 開始工作時會中斷走路。

「自主活動頻率…」視窗可以設定發呆的秒數、各類動作的比重，以及每種走路動畫的距離，畫面上會顯示走路大約佔多少、平均幾分鐘走一次。按「儲存」立即生效。

### 額度

額度資料由插件從 Paseo 讀取，每 5 分鐘最多讀一次，agent 跑完一輪後也會更新。插件要等第一次有 agent 跑過才拿得到 Paseo 連線，在那之前泡泡會顯示提示。

- **額度泡泡**：例如 `Claude 5h 26% wk 5%`，依用量顯示綠、黃、紅。預設只在選「顯示額度」後出現，也可以設成常駐。
- **額度動畫**：取所有帳號中用量最高的百分比分檔，從錢袋滿溢、如常、皺眉數錢、告急到分文不剩。檔位改變時播一次，沒變時每 30 分鐘提醒一次；角色忙的時候會等閒下來再播。

### 天氣

依出口 IP 粗略定位，用 [ipwho.is](https://ipwho.is) 和 [Open-Meteo](https://open-meteo.com) 查詢，不需要 API key。30 分鐘內重查會用上次的結果。下雪時，角色閒著就會播堆雪人。

### 碎碎念與對話

- **模型**：預設用已登入的 Claude Code CLI（Haiku）。也可以在「對話設定…」改用 OpenAI 格式（`/chat/completions`）的 API，例如 OpenAI、DeepSeek、OpenRouter 或本機 Ollama，填好網址、API Key、模型後可以按「測試連線」。
- **模型看得到的內容**：目前的訊息、最近幾輪對話、當地時間，以及依 IP 粗定位的天氣摘要。
- **自動碎碎念**：預設每 20~40 分鐘隨機說一句，可以從右鍵關閉。
- **朗讀**：對話回覆和手動碎碎念預設會念出來，使用微軟 Edge 線上神經語音（預設音色「曉伊」）。需要連網，念的文字會送到微軟合成。泡泡會等念完才收起，每則回覆旁也有「朗讀」按鈕。
- **聊天視窗**：可以換字體（內建粉圓體、微軟雅黑、楷體、宋體、Comic Sans、系統預設）和字體大小，設定會記住。最近 1,000 則訊息存在 `%APPDATA%\Pets\chat.json`。
- **配圖**：把 PNG、JPEG 或 GIF 放進 `%APPDATA%\Pets\stickers\`，桌寵就能替回覆選圖，頭頂先顯示圖片，下方接文字。可以在「對話設定…」開關，並設定每則最多 1~6 張（預設 1 張）。

> API Key 以明碼存在 `config.json` 的 `chat.api`。

## 設定

設定檔是 `%APPDATA%\Pets\config.json`，第一次執行時自動產生。大部分設定可以從右鍵選單改；直接改檔案後，請按右鍵「重新載入設定」。舊版設定檔（英文動畫名）會自動換成新的動畫清單，其他設定保留。

### 一般

| 欄位 | 說明 |
| --- | --- |
| `name` | 桌寵的名字，預設「溟月」；`chat.persona` 裡的 `{name}` 會換成它 |
| `size` | 桌寵寬度（px，200~800，預設 400），高度依比例；走路距離也跟著縮放 |
| `extraPets` | 額外小桌寵的數量 |
| `clickSound` / `clickVolume` | 點擊音效開關與音量（0~1，預設 0.5） |
| `alwaysOnTop` | 桌寵是否置頂（預設 `true`），托盤或右鍵「置頂」切換 |
| `usage` | 額度泡泡：`manual` 只在選「顯示額度」後顯示，`always` 常駐 |
| `balanceEvery` | 檔位沒變時每隔幾秒重播額度動畫；`0` 表示只在檔位改變時播 |

### 自主活動

| 欄位 | 說明 |
| --- | --- |
| `autonomous` | 是否自主活動；關閉則一直播待機 |
| `rest` | 兩次動作之間發呆的秒數，在 `min`~`max` 之間隨機 |
| `weights` | `turn`、`move` 的相對權重，設 0 停用該類 |
| `turn` | 轉身動畫 |
| `moves.default` | 走路預設參數：`minDist`/`maxDist` 距離範圍（px，以寬 400 為準）、`margin` 離螢幕邊緣的距離、`leadSec`/`tailSec` 動畫開頭和結尾原地不動的秒數 |
| `moves.actions` | 走路動畫，`clip` 是動畫名，每個可以個別覆寫上面的參數 |
| `categories` | 動作分類：`id` 名稱、`weight` 權重（和 `weights` 一起抽）、`actions` 動畫清單、`noMirror` 面向右時不播（用於含文字的動畫） |

### 動畫清單

| 欄位 | 說明 |
| --- | --- |
| `states` | agent 狀態動畫：`working`、`waiting` 有多段時輪播，`done`、`failed` 播一次 |
| `sleep` | 睡覺動畫：`start` 入睡、`loop` 循環、`end` 起床，各可列多段隨機挑；`loop` 設成 `[]` 則右鍵沒有睡覺 |
| `clicks` | 點擊反應動畫，設成 `[]` 則點擊不反應 |
| `impacts` | 撞得重時落地播的動畫，設成 `[]` 則不播 |
| `balance` | 額度動畫，依已用百分比由低到高排列；最後一段只在 100% 時播，其餘平均分檔（6 段時每 20% 一檔）。設成 `[]` 則不播 |

### 甩拋物理（`physics`）

| 欄位 | 說明 |
| --- | --- |
| `throw` | 放開時有速度就甩出去；關閉則放哪停哪 |
| `gravity` | 重力（px/s²） |
| `restitution` | 撞邊反彈保留的速度比例（0~1） |
| `groundFriction` | 落地後的摩擦，越大停得越快 |
| `ceilingBounce` | 撞到螢幕上緣是否反彈 |
| `throwPower` | 甩出速度倍率 |
| `squash` | 撞擊時壓扁回彈 |

### 對話（`chat`）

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
| `speak` / `speakMurmur` | 念出對話回覆與手動碎碎念／自動碎碎念也念 |
| `voice` / `volume` | Edge 語音音色（例如 `zh-CN-XiaoyiNeural`，空的為曉伊）與音量（0~1） |
| `talks` | 說話時隨機播的動畫 |
| `font` / `fontSize` | 聊天視窗的字體與大小 |

## 自訂動畫

動畫名稱對應 `pet/clips/<名稱>.webp`，沿用 dsh-pet 的檔名，共 115 段。

在 `%APPDATA%\Pets\clips\` 放同名的動態 WebP、APNG（`.png`）或 GIF，就能覆蓋內建素材；放新檔名的檔案，再到設定裡引用即可。

- 內建素材是 600×356，會依桌寵大小縮放。自己的素材請用同樣比例，角色站在正中央、腳在底部附近，預設面向左。
- 待機、被拖曳、下雪固定使用 `待机呼吸休闲`、`被鼠标拖拽悬空反馈`、`堆雪人`，要換就放同名檔案。

## 不經 Paseo 測試

```powershell
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:47321/state -ContentType application/json -Body '{"state":"working"}'
```

`state` 可以是 `idle`、`working`、`waiting`、`done`、`failed`。

## 已知限制

- 插件只追蹤它啟動後的事件，只認得它啟動後建立或跑過一輪的 agent。插件重載時已在執行的 agent，要等下一輪才會顯示。
- 115 段動畫以原尺寸動態 WebP 內嵌，exe 約 364 MB。600 px 寬以內很清楚，再放大會開始變糊。

## 授權

### 程式碼

[MIT 授權](LICENSE)，Copyright (c) 2026 Kaze。部分程式碼參考 dsh-pet（MIT，Copyright (c) 2026 PC2005-cloud）。

### 素材

`pet/clips/` 的動畫由 [dsh-pet](https://github.com/PC2005-cloud/dsh-pet)（commit `d789e63`）的 WebM 裁切、縮放後轉成動態 WebP。`吃饭·碗饭`、`是啊，吃什么` 因 Go 內嵌檔名的限制，改名為 `吃饭-碗饭`、`是啊,吃什么`。

Character/animation/sound assets © PC2005-cloud (dsh-pet, https://github.com/PC2005-cloud/dsh-pet),
licensed CC BY-NC-SA 4.0. Original character "溟月" by @上善无形
(https://space.bilibili.com/4456176); DeepSeek maid-whale design by @ZipZipPipe
(https://space.bilibili.com/4168597). Non-commercial only; derivative assets must be
shared under the same license.
