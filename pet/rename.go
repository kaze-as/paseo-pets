package main

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const maxNameLen = 12

// name 是桌寵目前的名字。
func (p *pet) name() string {
	if n := strings.TrimSpace(p.cfg.Name); n != "" {
		return n
	}
	return defaultName
}

// openRename 開一個小視窗幫桌寵取名。
func (p *pet) openRename() {
	if p.nameWin != nil {
		p.nameWin.Focus()
		return
	}
	input := ui.NewSignal(p.name())
	errText := ui.NewSignal("")

	var win *mygo.Window
	save := func() {
		n := strings.TrimSpace(input.Peek())
		switch {
		case n == "":
			errText.Set("名字不能是空的")
		case utf8.RuneCountInString(n) > maxNameLen:
			errText.Set("名字太長了（最多 12 個字）")
		default:
			win.Close()
			p.rename(n)
		}
	}

	win = mygo.NewWindow(mygo.WindowOptions{
		Title:           "取名",
		Width:           300,
		Height:          170,
		BackgroundColor: "light-dark(#f5f5f7, #202020)",
		DisableResize:   true,
		DisableMaximize: true,
		DisableMinimize: true,
		AlwaysOnTop:     true, // 桌寵也置頂，不然會被它蓋住
		Content: ui.View(func() {
			ui.Column().Style(s.Padding(16), s.Gap(10)).Children(func() {
				ui.Text("幫桌寵取個名字：").Style(s.FontSize(12))
				ui.TextInput(input).OnSubmit(save).Style(s.Width(s.Fill))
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
	p.nameWin = win
	win.OnClosed(func() { p.nameWin = nil })
}

// rename 存下新名字；對話視窗開著就重開一次換上新名字，桌寵也說一聲。
func (p *pet) rename(n string) {
	if n == p.name() {
		return
	}
	cfg := loadConfig() // 以檔案為準，只改名字
	cfg.Name = n
	saveConfig(cfg)
	p.cfg.Name = n
	if p.chatWin != nil {
		old := p.chatWin
		p.chatWin = nil
		old.Close()
		p.openChat()
	}
	p.say("好的！以後我就叫「"+n+"」了～", false)
}
