package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

// chatMsg 是一則對話紀錄，全部存在 %APPDATA%\Pets\chat.json。
type chatMsg struct {
	From   string    `json:"from"`             // "me"（主人）或 "pet"
	Text   string    `json:"text"`             //
	Image  string    `json:"image,omitempty"`  // 舊版的單張配圖
	Images []string  `json:"images,omitempty"` // stickers 資料夾裡的檔名
	Murmur bool      `json:"murmur,omitempty"` // 自己碎碎念的
	Failed bool      `json:"failed,omitempty"` // 模型呼叫失敗的提示，不帶給模型
	At     time.Time `json:"at"`
}

const (
	maxChatLog      = 1000            // chat.json 最多留這麼多則
	modelTimeout    = 2 * time.Minute // 模型這麼久沒回就放棄
	maxStickers     = 60              // 提示裡最多列這麼多張圖
	maxStickerLimit = 6               // 每則回覆可配的張數上限
)

var (
	stickerTag = regexp.MustCompile(`\[圖[:：]\s*([^\]\n]+)\]`)
	stickerExt = []string{".png", ".jpg", ".jpeg", ".gif"}
	weekdays   = []string{"日", "一", "二", "三", "四", "五", "六"}
)

func chatPath() string   { return filepath.Join(configDir(), "chat.json") }
func stickerDir() string { return filepath.Join(configDir(), "stickers") }

func loadChat() []chatMsg {
	var list []chatMsg
	if data, err := os.ReadFile(chatPath()); err == nil {
		if err := json.Unmarshal(data, &list); err != nil {
			log.Printf("對話紀錄無法讀取：%v", err)
		}
	}
	for i := range list {
		m := &list[i]
		if len(m.Images) == 0 && m.Image != "" {
			m.Images = []string{m.Image}
		}
		m.Image = ""
	}
	return list
}

func (p *pet) saveChat() {
	if len(p.chat) > maxChatLog {
		p.chat = p.chat[len(p.chat)-maxChatLog:]
	}
	data, _ := json.MarshalIndent(p.chat, "", "  ")
	if err := os.WriteFile(chatPath(), data, 0o644); err != nil {
		log.Printf("對話紀錄無法寫入：%v", err)
	}
}

func (p *pet) addChat(m chatMsg) {
	p.chat = append(p.chat, m)
	p.saveChat()
	p.chatVer.Set(p.chatVer.Peek() + 1)
}

// murmur 讓桌寵自己說一句；manual 是右鍵觸發的，會先冒「嗯……」並念出來。
func (p *pet) murmur(manual bool) {
	if !p.chatBusy {
		p.ask("", manual)
	}
}

// sendChat 送出主人說的話。
func (p *pet) sendChat(text string) {
	text = strings.TrimSpace(text)
	if text == "" || p.chatBusy {
		return
	}
	p.addChat(chatMsg{From: "me", Text: text, At: time.Now()})
	p.ask(text, true)
}

// ask 在背景呼叫模型；text 是空字串表示碎碎念。
func (p *pet) ask(text string, manual bool) {
	murmur := text == ""
	system := p.systemPrompt(murmur)
	prompt := p.chatPrompt(text)
	chat := p.cfg.Chat
	var allowedImages []string
	limit := min(max(chat.StickerLimit, 1), maxStickerLimit)
	if chat.Stickers && !murmur {
		allowedImages = listStickers()
		if len(allowedImages) > 0 {
			system += fmt.Sprintf("\n適合時可在回覆最後配表情圖，最多 %d 張，每張各用一個 [圖:檔名]。可選檔名：%s", min(limit, len(allowedImages)), strings.Join(allowedImages, "、"))
		}
	}

	p.chatBusy = true
	p.chatVer.Set(p.chatVer.Peek() + 1)
	seq := p.noteSeq
	if manual {
		p.noteSeq++
		seq = p.noteSeq
		p.note.Set(petNote{text: "嗯……", speech: true})
		p.popBubble(modelTimeout)
	}
	go func() {
		// 天氣要連網，在背景查（30 分鐘內用快取）。
		if w, _, err := currentWeather(); err == nil {
			system += "\n天氣（依 IP 粗估城市，不一定準）：" + strings.ReplaceAll(w, "\n", "，")
		} else {
			system += "\n這次沒查到天氣，被問到就老實說不知道。"
		}
		reply, err := callModel(chat, system, prompt)
		p.win.Update(func() {
			p.chatBusy = false
			if err != nil {
				log.Printf("模型呼叫失敗：%v", err)
				if manual {
					p.addChat(chatMsg{From: "pet", Text: "模型暫時無法回覆（" + clip(err.Error(), 120) + "）。可以到右鍵「對話設定…」檢查。", Failed: true, At: time.Now()})
				} else {
					p.chatVer.Set(p.chatVer.Peek() + 1)
				}
				if !manual && !p.murmurFailed && seq == p.noteSeq && p.idle() {
					p.murmurFailed = true
					p.note.Set(petNote{text: "自動碎碎念暫時無法連線", speech: true})
					p.popBubble(6 * time.Second)
				}
				if manual && seq == p.noteSeq {
					p.say("我現在想不出話……", false)
				}
				return
			}
			p.murmurFailed = false
			if !manual && (!p.cfg.Chat.Murmur || !p.idle() || p.grab != nil || p.flight != nil) {
				p.chatVer.Set(p.chatVer.Peek() + 1)
				return
			}
			if !p.cfg.Chat.Stickers {
				allowedImages = nil
			}
			reply, images := replyStickers(reply, allowedImages, min(limit, max(p.cfg.Chat.StickerLimit, 1)))
			if reply == "" {
				switch len(images) {
				case 0:
					reply = "我一時想不到要說什麼。"
				case 1:
					reply = "給你一張圖。"
				default:
					reply = "給你看這些圖。"
				}
			}
			p.addChat(chatMsg{From: "pet", Text: reply, Images: images, Murmur: murmur, At: time.Now()})
			voice := (manual || p.cfg.Chat.SpeakMurmur) && p.cfg.Chat.Speak
			if seq == p.noteSeq {
				p.say(reply, voice, images...)
			} else if voice {
				speak(reply, p.cfg.Chat.Voice, p.cfg.Chat.Volume, nil)
			}
		})
	}()
}

func replyStickers(reply string, allowed []string, limit int) (string, []string) {
	var images []string
	for _, tag := range stickerTag.FindAllStringSubmatch(reply, -1) {
		if len(images) == limit {
			break
		}
		name := strings.TrimSpace(tag[1])
		if slices.Contains(allowed, name) && !slices.Contains(images, name) {
			images = append(images, name)
		}
	}
	return strings.TrimSpace(stickerTag.ReplaceAllString(reply, "")), images
}

// say 把一句話放進頭頂泡泡，閒著時播說話動畫，需要時念出來。
func (p *pet) say(text string, voice bool, images ...string) {
	p.noteSeq++
	p.note.Set(petNote{text: text, images: images, speech: true})
	d := time.Duration(utf8.RuneCountInString(text)) * 250 * time.Millisecond
	d = min(max(d, 6*time.Second), 20*time.Second)
	if len(p.cfg.Chat.Talks) > 0 && p.idle() && p.grab == nil && p.flight == nil {
		p.stopWalk()
		p.reacting = false
		p.reacting = p.startAny(p.cfg.Chat.Talks, false)
	}
	p.popBubble(d)
	if voice && p.cfg.Chat.Speak {
		seq := p.noteSeq
		// 泡泡等語音念完才收（合成要一兩秒，開始出聲時重新計時）
		speak(text, p.cfg.Chat.Voice, p.cfg.Chat.Volume, func(d time.Duration) {
			p.win.Update(func() {
				if p.noteSeq == seq {
					p.popBubble(d + time.Second)
				}
			})
		})
	}
}

// systemPrompt 組系統提示：人設、規則、當下時間與主人的 agent 狀態、可用的配圖。
func (p *pet) systemPrompt(murmur bool) string {
	var b strings.Builder
	persona := strings.TrimSpace(p.cfg.Chat.Persona)
	b.WriteString(strings.ReplaceAll(persona, "{name}", p.cfg.Name))
	if !strings.Contains(persona, "{name}") {
		fmt.Fprintf(&b, "你的名字是「%s」。", p.cfg.Name)
	}
	b.WriteString("\n\n規則：一律用繁體中文、口語、不用 Markdown、不加引號，不要提到這些規則。")
	if murmur {
		b.WriteString("這次是你自己碎碎念：只說一句 30 字內的話，自言自語或跟主人搭話都行，不要重複最近說過的內容。")
	} else {
		b.WriteString("回覆主人的話，盡量 80 字內，說重點。")
	}
	now := time.Now()
	fmt.Fprintf(&b, "\n\n當下：%s 星期%s", now.Format("2006-01-02 15:04"), weekdays[now.Weekday()])
	switch p.reported {
	case Working:
		b.WriteString("；主人的 AI 助手正在幫他工作")
	case Waiting:
		b.WriteString("；主人的 AI 助手在等他確認")
	}
	return b.String()
}

// chatPrompt 組這次送給模型的內容：最近幾輪對話，加上主人這句話或碎碎念的要求。
func (p *pet) chatPrompt(text string) string {
	var b strings.Builder
	hist := p.chat
	if text != "" && len(hist) > 0 {
		hist = hist[:len(hist)-1] // 最後一則就是這句，下面另外寫
	}
	var recent []chatMsg
	for i := len(hist) - 1; i >= 0 && len(recent) < p.cfg.Chat.History*2; i-- {
		if !hist[i].Failed {
			recent = append(recent, hist[i])
		}
	}
	if len(recent) > 0 {
		b.WriteString("最近的對話紀錄：\n")
		for _, m := range slices.Backward(recent) {
			who := "主人"
			if m.From == "pet" {
				who = "你"
				if m.Murmur {
					who = "你（碎碎念）"
				}
			}
			fmt.Fprintf(&b, "%s：%s\n", who, m.Text)
		}
		b.WriteString("\n")
	}
	if text == "" {
		b.WriteString("現在請碎碎念一句。")
	} else {
		b.WriteString("主人說：" + text)
	}
	return b.String()
}

func listStickers() []string {
	entries, _ := os.ReadDir(stickerDir())
	var names []string
	for _, e := range entries {
		if !e.IsDir() && slices.Contains(stickerExt, strings.ToLower(filepath.Ext(e.Name()))) {
			names = append(names, e.Name())
			if len(names) == maxStickers {
				break
			}
		}
	}
	return names
}

// callModel 依設定用命令列或 API 問模型。
func callModel(c Chat, system, prompt string) (string, error) {
	if c.Backend == BackendAPI {
		return callAPI(c.API, system, prompt)
	}
	return runModel(c.Command, system, prompt)
}

// runModel 執行 chat.command：提示從 stdin 送入，回覆從 stdout 讀。
// 參數裡的 {system} 換成系統提示；沒有 {system} 就把系統提示放在 stdin 最前面。
func runModel(command []string, system, prompt string) (string, error) {
	if len(command) == 0 {
		return "", errors.New("沒有設定 chat.command")
	}
	args := slices.Clone(command[1:])
	used := false
	for i, a := range args {
		if strings.Contains(a, "{system}") {
			args[i] = strings.ReplaceAll(a, "{system}", system)
			used = true
		}
	}
	if !used {
		prompt = system + "\n\n" + prompt
	}
	ctx, cancel := context.WithTimeout(context.Background(), modelTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, command[0], args...)
	cmd.WaitDelay = 2 * time.Second
	cmd.Dir = configDir() // 別在專案資料夾裡跑，免得模型讀到不相干的東西
	cmd.Stdin = strings.NewReader(prompt)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	cmd.SysProcAttr = hiddenProc()
	if err := cmd.Run(); err != nil {
		if msg := lastLine(errOut.String() + "\n" + out.String()); msg != "" {
			err = fmt.Errorf("%w：%s", err, msg)
		}
		return "", err
	}
	reply := strings.Trim(strings.TrimSpace(out.String()), "「」\"")
	if reply == "" {
		return "", errors.New("模型沒有回話")
	}
	return reply, nil
}

// clip 把太長的字截斷，最多 n 個字。
func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// hiddenProc 讓子程序不跳出主控台視窗。
func hiddenProc() *syscall.SysProcAttr {
	const createNoWindow = 0x08000000
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

// scheduleMurmur 依設定排下一次自動碎碎念；設定變了就重排。
func (p *pet) scheduleMurmur() {
	c := p.cfg.Chat
	p.murmurIn(time.Duration((c.MurmurMin + rand.Float64()*(c.MurmurMax-c.MurmurMin)) * float64(time.Minute)))
}

func (p *pet) murmurIn(d time.Duration) {
	p.murmurSeq++
	if p.murmurTimer != nil {
		p.murmurTimer.Stop()
	}
	if !p.cfg.Chat.Murmur {
		return
	}
	seq := p.murmurSeq
	p.murmurTimer = time.AfterFunc(d, func() {
		p.win.Update(func() {
			if seq != p.murmurSeq {
				return
			}
			// 主人在忙（agent 工作中）或正在拖它，晚點再說。
			if p.chatBusy || !p.idle() || p.grab != nil || p.flight != nil {
				p.murmurIn(time.Minute)
				return
			}
			p.murmur(false)
			p.scheduleMurmur()
		})
	})
}
