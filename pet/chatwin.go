package main

import (
	_ "embed"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	meBg      = s.RGB(0, 122, 255)
	meText    = s.RGB(255, 255, 255)
	petBg     = s.LightDark(s.RGB(255, 255, 255), s.RGB(52, 52, 56))
	petText   = s.LightDark(s.RGB(30, 30, 34), s.RGB(235, 235, 240))
	failColor = s.RGB(200, 70, 70)
	timeColor = s.RGB(140, 140, 150)
)

// fontPresets 照 DSH 版的字體選項：顯示名稱與字型名稱，空的是系統預設。
var fontPresets = [][2]string{
	{"粉圓體", huninnFont},
	{"微軟雅黑", "Microsoft YaHei"},
	{"楷體", "KaiTi"},
	{"宋體", "SimSun"},
	{"Comic Sans", "Comic Sans MS"},
	{"系統預設", ""},
}

// huninnFont 是內建的 jf open 粉圓（SIL OFL 1.1，見 fonts/OFL-jf-openhuninn.txt）。
const huninnFont = "jf open huninn"

// oldCandyFont 是舊版內建軟糖體的名稱；設定檔裡若還是它，就當成粉圓。
const oldCandyFont = "ShangshouSoftCandy"

//go:embed fonts/jf-openhuninn-2.1.ttf
var huninnTTF []byte

func init() { ui.RegisterFont(huninnTTF, huninnFont) }

// stickerCache 存解碼過的配圖，nil 表示讀不到。
var stickerCache = map[string]*ui.Bitmap{}

func stickerBitmap(name string) *ui.Bitmap {
	if !filepath.IsLocal(name) || filepath.Base(name) != name {
		return nil
	}
	if b, ok := stickerCache[name]; ok {
		return b
	}
	var b *ui.Bitmap
	if data, err := os.ReadFile(filepath.Join(stickerDir(), name)); err == nil {
		b, _ = ui.DecodeBitmap(data)
	}
	stickerCache[name] = b
	return b
}

// openChat 開啟對話視窗，顯示本機紀錄與輸入框；上方可調字體與大小。
func (p *pet) openChat() {
	if p.chatWin != nil {
		p.chatWin.Focus()
		return
	}
	input := ui.NewSignal("")
	scroll := ui.NewScrollState()
	send := func() {
		if p.chatBusy {
			return
		}
		text := input.Peek()
		input.Set("")
		p.sendChat(text)
	}
	if p.cfg.Chat.Font == oldCandyFont {
		p.cfg.Chat.Font = huninnFont
	}
	size := ui.NewSignal(p.cfg.Chat.FontSize)
	var fonts []string
	font := ui.NewSignal("系統預設")
	for _, f := range fontPresets {
		fonts = append(fonts, f[0])
		if f[1] == p.cfg.Chat.Font {
			font.Set(f[0])
		}
	}
	family := func() string {
		for _, f := range fontPresets {
			if f[0] == font.Get() {
				return f[1]
			}
		}
		return ""
	}

	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "和" + p.cfg.Name + "聊天",
		Width:           380,
		Height:          540,
		BackgroundColor: "light-dark(#f5f5f7, #202020)",
		DisableMaximize: true,
		AlwaysOnTop:     true, // 桌寵也置頂，不然會被它蓋住
		Content: ui.View(func() {
			c := ui.Current()
			// 字體一改就存起來
			ui.Effect(func() {
				f, z := family(), size.Get()
				if f != p.cfg.Chat.Font || z != p.cfg.Chat.FontSize {
					p.cfg.Chat.Font, p.cfg.Chat.FontSize = f, z
					saveConfig(p.cfg)
				}
			})
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Font(family)).Children(func() {
				ui.Row().Style(s.Gap(6), s.PaddingX(12), s.PaddingTop(8), s.Align(s.Center)).Children(func() {
					ui.Text("字體").Style(s.FontSize(12))
					ui.Select(font, fonts).Style(s.Grow(1))
					ui.Text("大小").Style(s.FontSize(12))
					ui.Dynamic(func() { ui.Text(fmt.Sprint(size.Get())).Style(s.FontSize(12), s.Width(20)) })
					ui.Stepper(size, 10, 32, 1).Label("字體大小")
				})
				ui.ScrollView().TrackScroll(scroll).Style(s.Grow(1), s.Padding(12), s.Gap(8)).Children(func() {
					ui.Dynamic(func() {
						p.chatVer.Get()
						fs := size.Get()
						if len(p.chat) == 0 {
							ui.Text("還沒有聊過天。說點什麼吧！").Style(s.FontSize(fs-1), s.TextColor(timeColor), s.AlignSelf(s.Center))
						}
						for _, m := range p.chat {
							p.chatBubble(m, fs)
						}
						if p.chatBusy {
							ui.Text(p.cfg.Name+"在想……").Style(s.FontSize(fs-1), s.TextColor(timeColor))
						}
						// 有新訊息就捲到底。
						c.Post(func() { scroll.ScrollTo(0, math.MaxFloat32) })
					})
				})
				ui.Row().Style(s.Gap(8), s.Padding(12), s.Align(s.Center), s.FontSize(size)).Children(func() {
					ui.TextInput(input).Placeholder("跟" + p.cfg.Name + "說…（Enter 送出）").OnSubmit(send).Style(s.Grow(1))
					ui.PrimaryButton("送出").OnClick(send)
				})
			})
		}),
	})
	p.chatWin = win
	win.OnClosed(func() {
		if p.chatWin == win {
			p.chatWin = nil
		}
	})
}

// chatBubble 畫一則訊息；fs 是內文字體大小。
func (p *pet) chatBubble(m chatMsg, fs float64) {
	me := m.From == "me"
	bg, fg, align := petBg, petText, s.Start
	if me {
		bg, fg, align = meBg, meText, s.End
	}
	ui.Column().Style(s.AlignSelf(align), s.MaxWidth(280*fs/13), s.Gap(2)).Children(func() {
		ui.Column().Style(s.Background(bg), s.Radius(10), s.PaddingX(10), s.PaddingY(6), s.Gap(6)).Children(func() {
			color := fg
			if m.Failed {
				color = failColor
			}
			ui.Text(m.Text).Selectable().Style(s.FontSize(fs), s.TextColor(color))
			for _, name := range m.Images {
				if b := stickerBitmap(name); b != nil {
					ui.Image(b).Fit(ui.Contain).Label(name).Style(s.Width(160), s.Height(160))
				}
			}
		})
		label := m.At.Format("01/02 15:04")
		if m.Murmur {
			label += " 碎碎念"
		}
		ui.Row().Style(s.Gap(6), s.AlignSelf(align)).Children(func() {
			ui.Text(label).Style(s.FontSize(fs-3), s.TextColor(timeColor))
			if !me && !m.Failed && m.Text != "" {
				ui.Button("朗讀").OnClick(func() { speak(m.Text, p.cfg.Chat.Voice, p.cfg.Chat.Volume, nil) })
			}
		})
	})
}
