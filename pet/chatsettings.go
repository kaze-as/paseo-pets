package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// openChatSettings 開對話設定視窗：模型來源（Claude Code 或 OpenAI 格式 API）、人設、碎碎念與朗讀。
func (p *pet) openChatSettings() {
	if p.chatSettings != nil {
		p.chatSettings.Focus()
		return
	}
	c := p.cfg.Chat
	backend := ui.NewSignal(0)
	if c.Backend == BackendAPI {
		backend.Set(1)
	}
	url, key, model := ui.NewSignal(c.API.URL), ui.NewSignal(c.API.Key), ui.NewSignal(c.API.Model)
	persona := ui.NewSignal(c.Persona)
	murmur := ui.NewSignal(c.Murmur)
	num := func(v float64) *ui.Signal[string] { return ui.NewSignal(strconv.FormatFloat(v, 'f', -1, 64)) }
	murmurMin, murmurMax := num(c.MurmurMin), num(c.MurmurMax)
	stickerOn := ui.NewSignal(c.Stickers)
	stickerLimit := ui.NewSignal(float64(c.StickerLimit))
	speakOn, speakMurmur := ui.NewSignal(c.Speak), ui.NewSignal(c.SpeakMurmur)
	speakStates := ui.NewSignal(c.SpeakStates)
	volume := ui.NewSignal(c.Volume)
	// 音色下拉選單顯示中文名稱；config.json 裡自訂的其他音色就直接顯示名稱
	voiceNames := make([]string, 0, len(voices)+1)
	voiceLabel := c.Voice
	for _, v := range voices {
		voiceNames = append(voiceNames, v.label)
		if v.id == c.Voice || (c.Voice == "" && v.id == defaultVoice) {
			voiceLabel = v.label
		}
	}
	if !slices.Contains(voiceNames, voiceLabel) {
		voiceNames = append(voiceNames, voiceLabel)
	}
	voice := ui.NewSignal(voiceLabel)
	voiceID := func() string {
		for _, v := range voices {
			if v.label == voice.Peek() {
				return v.id
			}
		}
		return voice.Peek()
	}
	errText, testText := ui.NewSignal(""), ui.NewSignal("")
	testing := false

	var win *mygo.Window
	// form 把表單內容套到一份 Chat 設定上。
	form := func(c Chat) Chat {
		c.Backend = BackendCLI
		if backend.Peek() == 1 {
			c.Backend = BackendAPI
		}
		c.API = ChatAPI{URL: strings.TrimSpace(url.Peek()), Key: strings.TrimSpace(key.Peek()), Model: strings.TrimSpace(model.Peek())}
		return c
	}
	test := func() {
		if testing {
			return
		}
		testing = true
		testText.Set("測試中……")
		c := form(p.cfg.Chat)
		go func() {
			start := time.Now()
			reply, err := callModel(c, "用一句繁體中文、15 字內回覆，不加引號。", "打個招呼。")
			msg := fmt.Sprintf("成功（%.1f 秒）：%s", time.Since(start).Seconds(), reply)
			if err != nil {
				msg = "失敗：" + clip(err.Error(), 200)
			}
			win.Update(func() {
				testing = false
				testText.Set(msg)
			})
		}()
	}
	save := func() {
		lo, err1 := strconv.ParseFloat(strings.TrimSpace(murmurMin.Peek()), 64)
		hi, err2 := strconv.ParseFloat(strings.TrimSpace(murmurMax.Peek()), 64)
		f := form(Chat{})
		switch {
		case err1 != nil || err2 != nil || lo < 1 || hi < 1:
			errText.Set("碎碎念間隔請填 1 以上的分鐘數")
		case lo > hi:
			errText.Set("最短間隔不能大於最長間隔")
		case f.Backend == BackendAPI && (f.API.URL == "" || f.API.Model == ""):
			errText.Set("用 API 時，網址和模型都要填")
		default:
			cfg := loadConfig() // 以檔案為準，只改這幾項
			cfg.Chat = form(cfg.Chat)
			cfg.Chat.Persona = strings.TrimSpace(persona.Peek())
			cfg.Chat.Murmur = murmur.Peek()
			cfg.Chat.MurmurMin, cfg.Chat.MurmurMax = lo, hi
			cfg.Chat.Stickers = stickerOn.Peek()
			cfg.Chat.StickerLimit = int(math.Round(stickerLimit.Peek()))
			cfg.Chat.Speak, cfg.Chat.SpeakMurmur = speakOn.Peek(), speakMurmur.Peek()
			cfg.Chat.SpeakStates = speakStates.Peek()
			cfg.Chat.Volume = math.Round(volume.Peek()*100) / 100
			cfg.Chat.Voice = voiceID()
			saveConfig(cfg)
			p.reload()
			win.Close()
		}
	}

	label := func(t string) { ui.Text(t).Style(s.Width(64)) }
	field := func(t string, v *ui.Signal[string], placeholder string, password bool) {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			label(t)
			ui.TextInput(v).Placeholder(placeholder).Password(password).Style(s.Grow(1))
		})
	}
	hint := func(t string) {
		ui.Text(t).Style(s.FontSize(11), s.TextColor(timeColor))
	}

	win = mygo.NewWindow(mygo.WindowOptions{
		Title:           "對話設定",
		Width:           440,
		Height:          720,
		BackgroundColor: "light-dark(#f5f5f7, #202020)",
		DisableMaximize: true,
		DisableMinimize: true,
		AlwaysOnTop:     true, // 桌寵也置頂，不然會被它蓋住
		Content: ui.View(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					label("模型")
					ui.Segmented(backend, "Claude Code", "API")
				})
				ui.Dynamic(func() {
					if backend.Get() == 0 {
						hint("用這台電腦上已登入的 Claude Code（claude 指令）。要換命令可改 config.json 的 chat.command。")
						return
					}
					field("網址", url, "https://api.openai.com/v1", false)
					field("API Key", key, "本機的 Ollama 可留空", true)
					field("模型", model, "例如 gpt-4o-mini、deepseek-chat", false)
					hint("OpenAI 格式（/chat/completions）。例：DeepSeek https://api.deepseek.com/v1、OpenRouter https://openrouter.ai/api/v1、Ollama http://localhost:11434/v1。API Key 以明碼存在 config.json。")
				})
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Button("測試連線").OnClick(test)
					ui.Dynamic(func() {
						if t := testText.Get(); t != "" {
							ui.Text(t).Style(s.FontSize(12), s.Grow(1))
						}
					})
				})

				ui.Text("人設（{name} 會換成名字）").Style(s.FontSize(12))
				ui.TextArea(persona).Lines(3, 6).Style(s.Width(s.Fill))

				ui.Checkbox(murmur, "自動碎碎念")
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					label("間隔")
					ui.TextInput(murmurMin).OnSubmit(save).Style(s.Width(60))
					ui.Text("～")
					ui.TextInput(murmurMax).OnSubmit(save).Style(s.Width(60))
					ui.Text("分鐘")
				})

				ui.Checkbox(stickerOn, "回答配圖")
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					label("每則最多")
					ui.Slider(stickerLimit, 1, maxStickerLimit).Style(s.Grow(1))
					ui.Dynamic(func() { ui.Text(fmt.Sprintf("%d 張", int(math.Round(stickerLimit.Get())))).Style(s.Width(40)) })
				})
				hint("圖片目錄：" + stickerDir() + "。放入 PNG、JPG 或 GIF 圖片即可使用。")

				ui.Checkbox(speakOn, "念出對話回覆與手動碎碎念")
				ui.Checkbox(speakMurmur, "自動碎碎念也念")
				ui.Checkbox(speakStates, "念出工作狀態台詞")
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					label("音色")
					ui.Select(voice, voiceNames)
					ui.Button("試聽").OnClick(func() {
						speak("主人好，我是"+p.cfg.Name+"，這是我的聲音。", voiceID(), volume.Peek(), nil)
					})
				})
				hint("微軟 Edge 線上語音，要連網；念的文字會送到微軟合成。")
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					label("音量")
					ui.Slider(volume, 0, 1).Style(s.Grow(1))
					ui.Dynamic(func() { ui.Text(fmt.Sprintf("%d%%", int(math.Round(volume.Get()*100)))).Style(s.Width(40)) })
				})

				ui.Dynamic(func() {
					if e := errText.Get(); e != "" {
						ui.Text(e).Style(s.FontSize(12), s.TextColor(s.RGB(220, 60, 60)))
					}
				})
				ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
					ui.Button("取消").OnClick(func() { win.Close() })
					ui.PrimaryButton("儲存").OnClick(save)
				})
			})
		}),
	})
	p.chatSettings = win
	win.OnClosed(func() { p.chatSettings = nil })
}
