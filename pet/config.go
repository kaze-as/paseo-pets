package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

// Config 是閒置時自主活動的設定，存在 %APPDATA%\Pets\config.json。
type Config struct {
	// Size 是桌寵寬度（px，200~800），高度依比例；0 = 預設 400。
	Size int `json:"size"`
	// ExtraPets 是右鍵「新增桌寵」加的小桌寵數量，啟動時恢復。
	ExtraPets int `json:"extraPets"`
	// Name 是桌寵的名字，對話視窗與人設裡的 {name} 會用到。
	Name string `json:"name"`
	// Autonomous 為 false 時只原地播待機動畫。
	Autonomous bool `json:"autonomous"`
	// Rest：兩次自主動作之間發呆的秒數，在 min~max 之間隨機。
	Rest Rest `json:"rest"`
	// Weights 是發呆完要做動作時，轉身、走路的相對機率；其他分類的比重寫在 Categories。
	Weights Weights `json:"weights"`
	// Turn 是轉身動畫，播完會換方向。
	Turn []string `json:"turn"`
	// Moves 是走路動畫與距離。
	Moves Moves `json:"moves"`
	// Categories 是原地動作的分類，發呆完依比重抽一類，再從裡面隨機抽一段。
	Categories []Category `json:"categories"`
	// States 是插件回報 working／waiting／done／failed 時播的動畫；
	// working／waiting 有多段時一段播完接下一段，只有一段就循環。
	States map[State][]string `json:"states"`
	// StateLines 是切到各工作狀態時隨機說的台詞（小桌寵冒文字、主桌寵念出來）；留空的狀態不說話。
	StateLines map[State][]string `json:"stateLines"`
	// Sleep 是右鍵「睡覺」：先播 start，再循環 loop，叫醒時播 end；loop 留空就沒有睡覺。
	Sleep Sleep `json:"sleep"`
	// Clicks 是左鍵點擊角色時隨機播放的反應；留空則不反應。
	Clicks []string `json:"clicks"`
	// ClickSound：點一下角色時播放音效；ClickVolume 是音量 0~1。
	ClickSound  bool    `json:"clickSound"`
	ClickVolume float64 `json:"clickVolume"`
	// AlwaysOnTop：桌寵保持在其他視窗上面（托盤或右鍵「置頂」切換）。
	AlwaysOnTop bool `json:"alwaysOnTop"`
	// Physics 是拖曳甩拋的物理參數。
	Physics Physics `json:"physics"`
	// Impacts 是甩出去撞到螢幕邊緣時播的動畫；留空則不播。
	Impacts []string `json:"impacts"`
	// Usage 是 Paseo 額度泡泡："manual" 只在右鍵「顯示額度」後顯示一陣子、"always" 常駐。
	Usage string `json:"usage"`
	// Balance 是額度動畫，依已用百分比分檔（從幾乎沒用到用完）；最後一段只在用完時播。留空則不播。
	Balance []string `json:"balance"`
	// BalanceEvery：額度檔位沒變時，每隔幾秒重播一次；0 表示只在檔位改變時播。
	BalanceEvery int `json:"balanceEvery"`
	// Chat 是碎碎念與對話。
	Chat Chat `json:"chat"`
}

// Chat：模型用命令列呼叫，提示從 stdin 送入、回覆從 stdout 讀；參數裡的 {system} 會換成系統提示。
type Chat struct {
	Backend      string   `json:"backend"`      // "cli" 用 command；"api" 用 api（OpenAI 格式）
	Command      []string `json:"command"`      // 呼叫模型的命令
	API          ChatAPI  `json:"api"`          // OpenAI 格式的 API
	Persona      string   `json:"persona"`      // 人設：它是誰、用什麼口吻說話
	Murmur       bool     `json:"murmur"`       // 依週期自己碎碎念
	MurmurMin    float64  `json:"murmurMin"`    // 自動碎碎念的間隔（分鐘），在 min~max 之間隨機
	MurmurMax    float64  `json:"murmurMax"`    //
	History      int      `json:"history"`      // 帶給模型的最近對話輪數；0 不帶
	Stickers     bool     `json:"stickers"`     // 回話可配 %APPDATA%\Pets\stickers 裡的圖
	StickerLimit int      `json:"stickerLimit"` // 每則回覆最多配幾張圖
	Speak        bool     `json:"speak"`        // 念出對話回覆與手動碎碎念
	SpeakMurmur  bool     `json:"speakMurmur"`  // 自動碎碎念也念
	SpeakStates  bool     `json:"speakStates"`  // 念出工作狀態台詞
	Voice        string   `json:"voice"`        // Edge 線上語音的音色，例如 zh-CN-XiaoyiNeural；空的 = 曉伊
	Volume       float64  `json:"volume"`       // 音量 0~1
	Talks        []string `json:"talks"`        // 說話時隨機播的動畫
	FontSize     float64  `json:"fontSize"`     // 對話視窗的字體大小
	Font         string   `json:"font"`         // 對話視窗的字體；空的 = 系統預設
}

const (
	BackendCLI = "cli"
	BackendAPI = "api"
)

// ChatAPI 是 OpenAI 格式（/chat/completions）的 API；OpenAI、DeepSeek、OpenRouter、Gemini、Ollama 等都支援。
type ChatAPI struct {
	URL   string `json:"url"`   // 例如 https://api.openai.com/v1
	Key   string `json:"key"`   // API Key；本機的 Ollama 可留空
	Model string `json:"model"` // 模型名稱
}

// Physics：速度單位 px/s，重力 px/s²。
type Physics struct {
	Throw          bool    `json:"throw"`          // 放開時有速度就甩出去；關閉則放哪停哪
	Gravity        float64 `json:"gravity"`        // 甩出後的重力
	Restitution    float64 `json:"restitution"`    // 撞邊反彈保留的速度比例 0~1
	GroundFriction float64 `json:"groundFriction"` // 落地後水平速度衰減，越大停得越快
	CeilingBounce  bool    `json:"ceilingBounce"`  // 撞到螢幕上緣是否反彈
	ThrowPower     float64 `json:"throwPower"`     // 甩出速度倍率
	Squash         bool    `json:"squash"`         // 撞擊時壓扁回彈
}

type Rest struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

type Weights struct {
	Turn int `json:"turn"`
	Move int `json:"move"`
}

// Category：NoMirror 的動畫有文字，角色面向右（畫面翻轉）時不抽。
type Category struct {
	ID       string   `json:"id"`
	Weight   int      `json:"weight"`
	NoMirror bool     `json:"noMirror,omitempty"`
	Actions  []string `json:"actions"`
}

type Sleep struct {
	Start []string `json:"start"`
	Loop  []string `json:"loop"`
	End   []string `json:"end"`
}

type Moves struct {
	Default MoveParams   `json:"default"`
	Actions []MoveAction `json:"actions"`
}

// MoveParams：距離以像素計；leadSec/tailSec 是動畫開頭、結尾原地不動的秒數。
type MoveParams struct {
	MinDist float64 `json:"minDist"`
	MaxDist float64 `json:"maxDist"`
	Margin  float64 `json:"margin"`
	LeadSec float64 `json:"leadSec"`
	TailSec float64 `json:"tailSec"`
}

// MoveAction 的參數沒寫就用 Moves.Default。
type MoveAction struct {
	Clip    string   `json:"clip"`
	MinDist *float64 `json:"minDist,omitempty"`
	MaxDist *float64 `json:"maxDist,omitempty"`
	Margin  *float64 `json:"margin,omitempty"`
	LeadSec *float64 `json:"leadSec,omitempty"`
	TailSec *float64 `json:"tailSec,omitempty"`
}

func (a MoveAction) params(d MoveParams) MoveParams {
	set := func(dst *float64, v *float64) {
		if v != nil {
			*dst = *v
		}
	}
	set(&d.MinDist, a.MinDist)
	set(&d.MaxDist, a.MaxDist)
	set(&d.Margin, a.Margin)
	set(&d.LeadSec, a.LeadSec)
	set(&d.TailSec, a.TailSec)
	return d
}

func defaultConfig() Config {
	f := func(v float64) *float64 { return &v }
	// 動畫名稱就是檔名（不含副檔名），與 dsh-pet 的素材同名。
	return Config{
		Size:       defaultSize,
		Name:       "溟月",
		Autonomous: true,
		Rest:       Rest{Min: 10, Max: 30},
		Weights:    Weights{Turn: 10, Move: 20},
		Turn:       []string{"东张西望"},
		Moves: Moves{
			Default: MoveParams{MinDist: 50, MaxDist: 200, Margin: 20, LeadSec: 2, TailSec: 2},
			Actions: []MoveAction{
				{Clip: "螃蟹走路"},
				{Clip: "原地漂浮踏步", MinDist: f(30), MaxDist: f(100)},
				{Clip: "原地左转奔跑", MinDist: f(100), MaxDist: f(270), LeadSec: f(1.75), TailSec: f(4.8)},
			},
		},
		// 比重與 dsh-pet 相同。
		Categories: []Category{
			{ID: "小动作", Weight: 20, Actions: []string{
				"悠闲哼歌", "超大伸懒腰", "原地敲击桌面互动", "原地重力下蹲压缩", "哈欠连天",
				"原地小憩沉眠", "女仆屈膝礼仪", "被吓一跳", "小幅度原地360度旋转展示",
				"偷吃零食被抓住", "用鲸鱼尾巴拍打地面", "打瞌睡被惊醒", "照镜子", "整体换装试色",
				"轻快记录", "写代码", "摇扇纳凉", "晨间刷牙", "开心小跑", "侧身急躁跑"}},
			{ID: "玩耍", Weight: 20, Actions: []string{
				"原地专心玩魔方", "原地蹲下玩玩具汽车", "鲸鱼吐泡泡特效", "原地跳跃抓碎头顶物品",
				"玩游戏气急败坏", "玩水枪", "小提琴演奏", "蓝鲸现世", "优雅女仆舞", "轻快摇摆舞",
				"可爱宅舞", "吹气球", "动物环绕", "放风筝", "拆礼物", "变鸽子", "扑克魔术",
				"抽陀螺", "吹笛子", "蝴蝶蜜蜂环绕头顶开花", "撸猫", "凭空生花", "骑木马",
				"三球抛接", "踢毽子", "下五子棋", "荡秋千"}},
			{ID: "吃什么", Weight: 16, Actions: []string{
				"吃白饭", "大口吃零食", "吃Token", "吃早餐", "吃午餐", "吃晚餐", "吃冰淇淋融化",
				"吃大闸蟹", "吃糖葫芦", "吃长寿面", "吃西瓜", "涮火锅", "吃饭-碗饭", "吃饭团", "期待开饭"}},
			{ID: "时节", Weight: 14, Actions: []string{
				"被落叶淹没", "中秋赏月吃月饼", "堆雪人", "放烟花", "吃粽子", "吃年糕", "吃青团",
				"吃腊八粥", "吃重阳糕", "收红包", "写福字", "穿针乞巧", "舞狮头", "讨糖南瓜灯",
				"插茱萸赏菊", "放河灯", "萌化小幽灵", "装点圣诞树", "放孔明灯", "吃汤圆", "吃饺子"}},
			{ID: "文字", Weight: 10, NoMirror: true, Actions: []string{"是啊,吃什么", "深度思考碎碎念"}},
		},
		States: map[State][]string{
			Working: {"工作状态-思考冒泡", "工作状态-忙碌点按", "工作状态-清点归档"},
			Waiting: {"工作状态-原地踱步张望"},
			Done:    {"工作状态-雀跃庆祝"},
			Failed:  {"工作状态-垂头叹气冒汗"},
		},
		StateLines: map[State][]string{
			Working: {"收到！開始幫主人處理囉～", "交給我吧，主人稍等一下下！", "努力工作中，主人記得喝口水休息一下～", "好的主人，這就開始動工！"},
			Waiting: {"主人主人，這邊需要你確認一下喔！", "等一下喔主人，這個操作要你點頭才行～", "主人，有個確認視窗在等你呢！", "卡在確認這一步了，麻煩主人看一下～"},
			Done:    {"主人，這輪完成囉！快來看看吧～", "大功告成！主人請驗收～", "全部搞定了喔，主人辛苦啦！", "做好囉！主人快來檢查一下吧～"},
			Failed:  {"嗚……剛剛出了一點狀況，主人來看看吧。", "抱歉主人，這輪好像失敗了……", "哎呀，碰到錯誤了，需要主人幫幫忙！", "出錯了呢……主人別著急，我們一起看看吧。"},
		},
		Sleep:  Sleep{Start: []string{"睡觉-开始"}, Loop: []string{"睡觉-循环"}, End: []string{"睡觉-起来"}},
		Clicks: []string{"点击回应-开心跃动", "点击回应-害羞惊讶", "点击回应-傲娇生气", "点击回应-挠痒咯咯笑", "点击回应-元气挥手"},
		// 與 dsh-pet 相同：音量 0.5。
		ClickSound:  true,
		ClickVolume: 0.5,
		AlwaysOnTop: true,
		Physics: Physics{
			Throw: true, Gravity: 1400, Restitution: 0.78, GroundFriction: 2.5,
			CeilingBounce: true, ThrowPower: 1, Squash: true,
		},
		Impacts: []string{"碰撞回应-眩晕扶额"},
		Usage:   UsageManual,
		Balance: []string{"余额-钱袋满溢", "余额-金袋叮当", "余额-钱袋如常", "余额-数金皱眉", "余额-袋空如洗", "余额-分文不剩"},
		// 與 dsh-pet 預設相同：30 分鐘。
		BalanceEvery: 1800,
		Chat: Chat{
			// 預設用本機已登入的 Claude Code；不開工具、不留 session。
			Backend: BackendCLI,
			API:     ChatAPI{URL: "https://api.openai.com/v1"},
			Command: []string{"claude", "-p", "--model", "haiku", "--tools", "", "--no-session-persistence",
				"--system-prompt", "{system}"},
			Persona: "你是「{name}」，一隻住在主人電腦桌面上的女僕鯨魚桌寵，個性溫柔、有點俏皮，" +
				"會關心主人累不累、有沒有喝水。稱呼使用者為「主人」。",
			Murmur: true, MurmurMin: 20, MurmurMax: 40,
			History:  10,
			Stickers: true, StickerLimit: 1,
			Speak:    true, SpeakStates: true,
			Volume:   0.8,
			Talks:    []string{"碎碎念-擦桌碎碎念", "碎碎念-发呆碎碎念", "碎碎念-对屏碎碎念"},
			FontSize: 15,
		},
	}
}

// configDir 是設定檔與自訂動畫（clips 子資料夾）所在的資料夾。
func configDir() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "Pets")
}

// loadConfig 讀取設定；檔案不存在時寫入預設值，方便使用者修改。
func loadConfig() Config {
	cfg := defaultConfig()
	data, err := os.ReadFile(filepath.Join(configDir(), "config.json"))
	if errors.Is(err, fs.ErrNotExist) {
		saveConfig(cfg)
		return cfg
	}
	if err == nil {
		err = json.Unmarshal(data, &cfg)
	}
	if err != nil {
		log.Printf("設定檔無法讀取，改用預設值：%v", err)
		return defaultConfig()
	}
	return cfg
}

func saveConfig(cfg Config) {
	data, _ := json.MarshalIndent(cfg, "", "  ")
	os.MkdirAll(configDir(), 0o755)
	if err := os.WriteFile(filepath.Join(configDir(), "config.json"), append(data, '\n'), 0o644); err != nil {
		log.Printf("設定檔無法寫入：%v", err)
	}
}

// readClip 先找使用者的 clips 資料夾（webp、png、gif），再找內建動畫。
func readClip(name string) ([]byte, error) {
	for _, ext := range []string{".webp", ".png", ".gif"} {
		if data, err := os.ReadFile(filepath.Join(configDir(), "clips", name+ext)); err == nil {
			return data, nil
		}
	}
	return clipFS.ReadFile("clips/" + name + ".webp")
}

// isBuiltinClip 判斷 data 是不是內建動畫（沒被使用者的同名素材換掉）。
func isBuiltinClip(name string, data []byte) bool {
	b, err := clipFS.ReadFile("clips/" + name + ".webp")
	return err == nil && bytes.Equal(b, data)
}
