package main

import (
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

// stickerCache 存解碼過的配圖，nil 表示讀不到。
var stickerCache = map[string]*ui.Bitmap{}

func stickerBitmap(name string) *ui.Bitmap {
	if b, ok := stickerCache[name]; ok {
		return b
	}
	var b *ui.Bitmap
	if data, err := os.ReadFile(filepath.Join(stickerDir(), filepath.Base(name))); err == nil {
		b, _ = ui.DecodeBitmap(data)
	}
	stickerCache[name] = b
	return b
}

// openChat 開啟對話視窗，顯示本機紀錄與輸入框。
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

	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "和" + p.name() + "聊天",
		Width:           380,
		Height:          540,
		BackgroundColor: "light-dark(#f5f5f7, #202020)",
		DisableMaximize: true,
		AlwaysOnTop:     true, // 桌寵也置頂，不然會被它蓋住
		Content: ui.View(func() {
			c := ui.Current()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.ScrollView().TrackScroll(scroll).Style(s.Grow(1), s.Padding(12), s.Gap(8)).Children(func() {
					ui.Dynamic(func() {
						p.chatVer.Get()
						if len(p.chat) == 0 {
							ui.Text("還沒有聊過天。說點什麼吧！").Style(s.FontSize(12), s.TextColor(timeColor), s.AlignSelf(s.Center))
						}
						for _, m := range p.chat {
							p.chatBubble(m)
						}
						if p.chatBusy {
							ui.Text(p.name()+"在想……").Style(s.FontSize(12), s.TextColor(timeColor))
						}
						// 有新訊息就捲到底。
						c.Post(func() { scroll.ScrollTo(0, math.MaxFloat32) })
					})
				})
				ui.Row().Style(s.Gap(8), s.Padding(12), s.Align(s.Center)).Children(func() {
					ui.TextInput(input).Placeholder("跟" + p.name() + "說…（Enter 送出）").OnSubmit(send).Style(s.Grow(1))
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

func (p *pet) chatBubble(m chatMsg) {
	me := m.From == "me"
	bg, fg, align := petBg, petText, s.Start
	if me {
		bg, fg, align = meBg, meText, s.End
	}
	ui.Column().Style(s.AlignSelf(align), s.MaxWidth(280), s.Gap(2)).Children(func() {
		ui.Column().Style(s.Background(bg), s.Radius(10), s.PaddingX(10), s.PaddingY(6), s.Gap(6)).Children(func() {
			color := fg
			if m.Failed {
				color = failColor
			}
			ui.Text(m.Text).Selectable().Style(s.FontSize(13), s.TextColor(color))
			if m.Image != "" {
				if b := stickerBitmap(m.Image); b != nil {
					ui.Image(b).Fit(ui.Contain).Label(m.Image).Style(s.Width(160), s.Height(160))
				}
			}
		})
		label := m.At.Format("01/02 15:04")
		if m.Murmur {
			label += " 碎碎念"
		}
		ui.Row().Style(s.Gap(6), s.AlignSelf(align)).Children(func() {
			ui.Text(label).Style(s.FontSize(10), s.TextColor(timeColor))
			if !me && !m.Failed && m.Text != "" {
				ui.Button("朗讀").OnClick(func() { speak(m.Text, p.cfg.Chat.Voice, p.cfg.Chat.Volume, nil) })
			}
		})
	})
}
