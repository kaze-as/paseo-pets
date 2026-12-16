// Pets 是一隻隨 Paseo agent 狀態切換動畫的 Windows 桌寵。
package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
)

const (
	// 動畫是 dsh-pet 素材（640×360）去掉四周一點邊，600×356；道具、特效會超出角色，所以比角色寬很多。
	clipW, clipH0    = 600, 356
	defaultSize      = 400 // 預設寬度（px）
	minSize, maxSize = 200, 800
	bubbleH          = 64  // 動畫上方留給額度泡泡的高度
	bubbleW          = 240 // 泡泡最寬
)

// layout 是某個寬度下的視窗與角色尺寸。
type layout struct {
	w, h, clipH int
	// char 是角色在視窗內的大致範圍，只有這裡接收滑鼠，其他地方點擊穿透。
	char mygo.Rectangle
}

func newLayout(w int) layout {
	if w == 0 {
		w = defaultSize
	}
	w = min(max(w, minSize), maxSize)
	clipH := (clipH0*w + clipW/2) / clipW
	return layout{w: w, h: bubbleH + clipH, clipH: clipH,
		char: mygo.Rectangle{X: scaled(120, w), Y: bubbleH + scaled(14, w), Width: scaled(160, w), Height: scaled(206, w)}}
}

// scaled 把預設大小（400 寬）時的數值換算成寬度 w 時的數值。
func scaled(v, w int) int { return (v*w + defaultSize/2) / defaultSize }

// feet 是角色腳底在視窗內的高度。
func (l layout) feet() int { return l.char.Y + l.char.Height }

// scale 是相對預設大小的比例，走路距離等跟著縮放。
func (l layout) scale() float64 { return float64(l.w) / defaultSize }

func main() {
	mygo.App.SetName("Pets")

	addr := "127.0.0.1:47321"
	if v := os.Getenv("PETS_ADDR"); v != "" {
		addr = v
	}

	p := newPet()
	pack.main = p

	mygo.App.WhenReady(func() {
		// 沒有記住的位置時，放在主螢幕右下角。
		wa := mygo.Screen.PrimaryDisplay().WorkArea
		p.open(&mygo.Point{X: wa.X + wa.Width - p.lay.w - 24, Y: wa.Y + wa.Height - p.lay.h}, "pet")
		for range p.cfg.ExtraPets {
			pack.addManual()
		}
		setupTray()

		serve(addr, func(s State, u *[]Usage, agents map[string]State) {
			p.win.Update(func() {
				if u != nil {
					p.usage.Set(u)
				}
				prev := p.reported
				p.expireAfter(staleAfter, p.win.Update, func() { p.report(Idle) })
				p.report(s)
				if agents == nil && s != prev {
					p.announceState(s) // 舊版插件沒有 agent 清單，由主桌寵自己說
				}
				if u != nil {
					p.checkBalance(*u)
				}
				if agents != nil {
					pack.sync(agents)
				}
			})
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
