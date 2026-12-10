# Paseo Pets

隨 Paseo agent 狀態切換動畫的 Windows 原生桌寵（Go + MyGo，不用 Electron）。

- `pet/`：桌寵本體，監聽 `127.0.0.1:47321`（環境變數 `PETS_ADDR` 可改）。
- `plugin/`：Paseo 插件，把 agent 狀態 POST 給桌寵（`PETS_URL` 可改），並在 Paseo 側邊欄底部與 Ctrl+K 指令面板提供「啟動桌寵」（已開著就不重開；預設啟動 `plugin` 旁的 `pet\pets.exe`，`PETS_EXE` 可改）。

## 使用

```powershell
# 桌寵
cd pet
# asyncpreemptoff：關掉 Go 改寫執行緒暫存器的搶佔方式，避免卡巴斯基當成漏洞攻擊（PDM:Exploit）刪除
go build -ldflags "-H windowsgui -X runtime.godebugDefault=asyncpreemptoff=1" -o pets.exe .
.\pets.exe

# 插件（只需安裝一次）
cd ..\plugin
npm install
paseo plugin install .
```

拖曳角色可移動位置（下次開啟會記住）；拖著快速放開會把角色甩出去，受重力落下、撞螢幕邊緣反彈並壓扁，撞得重時落地播眩暈動畫。滑鼠和觸控螢幕都能用。左鍵點一下角色會發出音效並隨機播一段反應動畫，播完回到原本的狀態。右鍵選單：「顯示額度」、「查詢天氣」（依出口 IP 粗略定位，用 [ipwho.is](https://ipwho.is) 與 [Open-Meteo](https://open-meteo.com) 查目前天氣、今天高低溫與降雨機率，免 key、免設定；30 分鐘內重查用上次結果；下雪時角色閒著就播堆雪人）、「睡覺」／「叫醒」（入睡 → 循環睡覺 → 起床，睡著時不自主活動、不碎碎念，點一下角色也會叫醒）、「取名…」、「自主活動」開關、「自主活動頻率…」、「對話設定…」、「大小」（小 300／中 400／大 500／特大 600 px 寬，腳的位置不變）、「甩拋」開關、「點擊音效」開關、「常駐顯示額度」開關、「重新載入設定」、「退出」。

右鍵選「顯示額度」，頭頂會顯示 Paseo 各帳號的額度用量（例如 `Claude 5h 26% wk 5%`，依用量變綠／黃／紅），同時依用量播一段額度動畫，播完泡泡自動收起（agent 工作中時只顯示泡泡）。資料由插件從 Paseo 讀取，每 5 分鐘最多讀一次，agent 跑完一輪後也會更新；插件要等第一次有 agent 跑過才拿得到 Paseo 連線，在那之前泡泡會顯示提示。

額度動畫也會自動播：取所有帳號中用得最多的百分比分檔，從錢袋滿溢、如常、皺眉數錢、告急到分文不剩（用完）。檔位改變時播一次，檔位沒變則每 30 分鐘提醒一次；角色忙（agent 工作中、被拖著）時會等閒下來再播。

### 碎碎念與對話

右鍵選「碎碎念」可以讓桌寵說一句，選「對話…」可以打字聊天，視窗上方可換字體（照 DSH 版：內建粉圓體、微軟雅黑、楷體、宋體、Comic Sans、系統預設）與調整字體大小（會記住）。自動碎碎念預設每隔 20 到 40 分鐘隨機觸發，可從右鍵關閉。對話回覆和手動碎碎念預設會念出來（跟 dsh-pet 一樣用微軟 Edge 線上神經語音，預設音色「曉伊」，需要連網，念的文字會送到微軟合成），泡泡會等念完才收；也可按每則回覆旁的「朗讀」。

預設使用已登入的 Claude Code CLI（Haiku）；右鍵「對話設定…」可改用 OpenAI 格式（`/chat/completions`）的 API，例如 OpenAI、DeepSeek、OpenRouter 或本機 Ollama，填網址、API Key、模型後可按「測試連線」。同一視窗也能改人設、自動碎碎念間隔、朗讀音色與音量。API Key 以明碼存在 `config.json` 的 `chat.api`。模型會收到目前訊息、最近的對話，以及當地時間和 IP 粗定位的天氣摘要。最近 1,000 則訊息存於 `%APPDATA%\Pets\chat.json`，關掉視窗或重開桌寵後仍可查看。

將 PNG、JPEG 或 GIF 放進 `%APPDATA%\Pets\stickers\`，桌寵就能為對話回覆選圖。桌寵頭頂會先顯示圖片，下方接回覆文字，完整內容也會留在聊天視窗。在桌寵的右鍵選單「對話設定…」可以開關「回答配圖」，並選擇每則回覆最多 1～6 張，預設 1 張。可以在 `config.json` 的 `chat` 調整 `murmurMin`、`murmurMax`（分鐘）、`history`（帶給模型的輪數）、`stickers`、`stickerLimit`、`speakMurmur`、`voice` 或 `volume`，再從右鍵重新載入設定。

### 自主活動

閒置時先原地發呆一段時間（預設 10~30 秒隨機），再依權重抽轉身、走路，或播一段小動作、玩耍、吃什麼、時節或文字動畫。走路會隨機選水平、垂直或斜向，水平分量跟隨角色朝向。距離依各走路動畫的設定，碰到目前螢幕的工作區邊界時會縮短路程。拖曳或 agent 開始工作時會中斷走路。內建 dsh-pet 全部 115 段動畫，agent 工作中會輪流播思考、忙碌、歸檔，等待確認、完成、失敗各有動畫。

右鍵「自主活動頻率…」可直接輸入發呆的最短／最長秒數、各類動作的比重（會顯示走路約佔多少、平均幾分鐘走一次），以及每種走路動畫每次移動的最短／最長距離，按「儲存」立即生效。其餘設定檔在 `%APPDATA%\Pets\config.json`（第一次執行自動產生），改完按右鍵「重新載入設定」：

| 欄位 | 說明 |
| --- | --- |
| `name` | 桌寵的名字（預設「溟月」），用在對話視窗；`chat.persona` 裡的 `{name}` 會換成它 |
| `size` | 桌寵寬度（px，200~800，預設 400），高度依比例；走路距離跟著縮放 |
| `autonomous` | 是否自主活動；關閉則一直播待機 |
| `rest` | 兩次動作之間發呆的秒數，`min`~`max` 之間隨機 |
| `weights` | `turn` / `move` 的相對權重，設 0 停用該類 |
| `turn` | 轉身動畫 |
| `moves.default` | 走路預設參數：`minDist`/`maxDist` 距離範圍（px，以寬 400 為準）、`margin` 離螢幕邊緣距離、`leadSec`/`tailSec` 動畫開頭／結尾原地不動的秒數 |
| `moves.actions` | 走路動畫，每個可個別覆寫上述參數 |
| `categories` | 動作分類：`id` 名稱、`weight` 相對權重（和 `weights` 一起抽）、`actions` 動畫清單、`noMirror` 面向右時不播（含文字的動畫） |
| `states` | agent 狀態動畫：`working`／`waiting` 有多段時一段接一段輪播，`done`／`failed` 播一次 |
| `sleep` | 睡覺動畫：`start` 入睡、`loop` 循環、`end` 起床，各可列多段隨機挑；`loop` 設成 `[]` 則右鍵沒有睡覺 |
| `clicks` | 點擊反應動畫，設成 `[]` 則點擊不反應 |
| `clickSound` / `clickVolume` | 點擊音效開關與音量（0~1，預設 0.5；音效取自 dsh-pet） |
| `physics` | 甩拋物理：`throw` 開關、`gravity` 重力（px/s²）、`restitution` 反彈保留的速度比例、`groundFriction` 落地後滑行的摩擦、`ceilingBounce` 撞上緣是否反彈、`throwPower` 甩出力道倍率、`squash` 撞擊時壓扁 |
| `impacts` | 撞得重時落地播的動畫，設成 `[]` 則不播 |
| `usage` | 額度泡泡：`manual` 只在右鍵「顯示額度」後顯示、`always` 常駐 |
| `balance` | 額度動畫，依已用百分比由低到高排列；最後一段只在 100% 時播，其餘平均分檔（6 段時每 20% 一檔）。設成 `[]` 則不播 |
| `balanceEvery` | 檔位沒變時每隔幾秒重播一次額度動畫，`0` 表示只在檔位改變時播 |

動畫名稱對應 `pet/clips/<名稱>.webp`（沿用 dsh-pet 的檔名）。想換成自己的素材，在 `%APPDATA%\Pets\clips\` 放同名的動態 WebP、APNG（`.png`）或 GIF 即可覆蓋內建素材，或放新檔案後在設定裡引用。內建素材 600×356（dsh-pet 的 640×360 去掉四周一點邊），會依大小縮放；自己的素材用同樣比例，角色站在正中央、腳在底部附近，素材預設面向左。待機、拖曳、下雪各固定用 `待机呼吸休闲`、`被鼠标拖拽悬空反馈`、`堆雪人`，換同名檔案即可。

舊版設定檔（英文動畫名）第一次執行時會自動換成新的動畫清單，其他設定保留。

不經 Paseo 也能手動測試：

```powershell
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:47321/state -ContentType application/json -Body '{"state":"working"}'
```

狀態：`idle`、`working`、`waiting`、`done`、`failed`。多個 agent 時優先序為 等待確認 > 工作 > 最近一輪的完成／失敗 > 閒置；完成／失敗動畫播一次後回閒置。桌寵 90 秒沒收到狀態也會回閒置。

## 已知限制

- 插件只追蹤啟動後的事件；插件重載時已在執行的 agent，要等下一輪才會顯示。
- 115 段動畫以原尺寸動態 WebP 內嵌（放大到 600 px 寬也清楚），exe 約 364 MB。超過 600 px 會開始變糊。

## 素材授權

`pet/clips/` 的動畫由 [dsh-pet](https://github.com/PC2005-cloud/dsh-pet)（commit `d789e63`）的 WebM 裁切、縮放轉成動態 WebP（`吃饭·碗饭`、`是啊，吃什么` 因 Go 內嵌檔名限制改為 `吃饭-碗饭`、`是啊,吃什么`）。

Character/animation/sound assets © PC2005-cloud (dsh-pet, https://github.com/PC2005-cloud/dsh-pet),
licensed CC BY-NC-SA 4.0. Original character "溟月" by @上善无形
(https://space.bilibili.com/4456176); DeepSeek maid-whale design by @ZipZipPipe
(https://space.bilibili.com/4168597). Non-commercial only; derivative assets must be
shared under the same license.

本專案的程式碼部分參考 dsh-pet（MIT, Copyright (c) 2026 PC2005-cloud）。
