package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"

	"github.com/egoist/mygo"
)

// tray 是系統托盤圖示：左鍵切換顯示，右鍵選單可顯示／隱藏桌寵、切換置頂、退出。
var tray *mygo.Tray

// hidden 是使用者從托盤把桌寵藏起來；之後新開的小桌寵也一起藏。
var hidden bool

func setupTray() {
	t, err := mygo.NewTray(mygo.TrayOptions{ID: "pets", Icon: trayIcon(), ToolTip: "Pets"})
	if err != nil {
		log.Println("托盤：", err)
		return
	}
	tray = t
	t.OnClick(func() { setHidden(!hidden) })
	refreshTray()
}

// refreshTray 依目前狀態重建托盤選單，讓勾選與實際一致。
func refreshTray() {
	if tray == nil {
		return
	}
	tray.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "顯示桌寵", Type: mygo.MenuItemCheckbox, Checked: !hidden,
			Click: func(*mygo.MenuItem, *mygo.Window) { setHidden(!hidden) }},
		{Label: "置頂", Type: mygo.MenuItemCheckbox, Checked: pack.main.cfg.AlwaysOnTop,
			Click: func(*mygo.MenuItem, *mygo.Window) { setTopMost(!pack.main.cfg.AlwaysOnTop) }},
		mygo.Separator(),
		{Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	}))
}

// allPets 是主桌寵與所有小桌寵。
func allPets() []*pet {
	ps := []*pet{pack.main}
	for _, p := range pack.agents {
		ps = append(ps, p)
	}
	return append(ps, pack.manual...)
}

func setHidden(v bool) {
	hidden = v
	for _, p := range allPets() {
		p.applyHidden()
	}
	refreshTray()
}

// applyHidden 讓單一桌寵跟上 hidden；顯示時不搶焦點。
func (p *pet) applyHidden() {
	if p.win == nil {
		return
	}
	if hidden {
		p.win.Hide()
		if p.reply != nil {
			p.reply.Hide()
		}
	} else {
		p.win.ShowInactive()
		p.refreshReply()
	}
}

func setTopMost(v bool) {
	pack.main.cfg.AlwaysOnTop = v
	saveConfig(pack.main.cfg)
	for _, p := range allPets() {
		p.cfg.AlwaysOnTop = v
		if p.win != nil {
			p.win.SetAlwaysOnTop(v)
		}
		if p.reply != nil {
			p.reply.SetAlwaysOnTop(v)
		}
	}
	refreshTray()
}

// trayIcon 畫一個 32×32 的藍色小鯨魚頭（圓＋兩隻眼睛）。
func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	body := color.NRGBA{R: 86, G: 156, B: 255, A: 255}
	eye := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	for y := range 32 {
		for x := range 32 {
			dx, dy := float64(x)-15.5, float64(y)-16.5
			if dx*dx+dy*dy <= 14*14 {
				img.Set(x, y, body)
			}
			for _, ex := range []float64{10.5, 20.5} {
				ex, ey := float64(x)-ex, float64(y)-14.5
				if ex*ex+ey*ey <= 2.6*2.6 {
					img.Set(x, y, eye)
				}
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
