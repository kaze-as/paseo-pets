// Pets 是一隻隨 Paseo agent 狀態切換動畫的 Windows 桌寵。
package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	// 動畫是 dsh-pet 素材（640×360）去掉四周一點邊，600×356；道具、特效會超出角色，所以比角色寬很多。
	clipW, clipH0    = 600, 356
	defaultSize      = 400 // 預設寬度（px）
	minSize, maxSize = 200, 800
	bubbleH          = 64  // 動畫上方留給額度泡泡的高度
	bubbleW          = 240 // 泡泡最寬
)

// 依寬度算出的尺寸，setSize 設定。
var (
	winW, winH, clipH int
	// character 是角色在視窗內的大致範圍，只有這裡接收滑鼠，其他地方點擊穿透。
	character mygo.Rectangle
)

// setSize 依寬度設定視窗與角色尺寸，回傳實際採用的寬度。
func setSize(w int) int {
	if w == 0 {
		w = defaultSize
	}
	w = min(max(w, minSize), maxSize)
	winW = w
	clipH = (clipH0*w + clipW/2) / clipW
	winH = bubbleH + clipH
	character = mygo.Rectangle{X: scaled(120, w), Y: bubbleH + scaled(14, w), Width: scaled(160, w), Height: scaled(206, w)}
	return w
}

// scaled 把預設大小（400 寬）時的數值換算成寬度 w 時的數值。
func scaled(v, w int) int { return (v*w + defaultSize/2) / defaultSize }

// feetY 是寬度 w 時角色腳底在視窗內的高度。
func feetY(w int) int { return bubbleH + scaled(14, w) + scaled(206, w) }

// sizeScale 是目前大小相對預設大小的比例，走路距離等跟著縮放。
func sizeScale() float64 { return float64(winW) / defaultSize }

func main() {
	mygo.App.SetName("Pets")

	addr := "127.0.0.1:47321"
	if v := os.Getenv("PETS_ADDR"); v != "" {
		addr = v
	}

	p := newPet()
	setSize(p.cfg.Size)

	mygo.App.WhenReady(func() {
		opts := mygo.WindowOptions{
			Title:         "Pets",
			Width:         winW,
			Height:        winH,
			Frameless:     true,
			Transparent:   true,
			AlwaysOnTop:   true,
			SkipTaskbar:   true,
			DisableResize: true,
			DisableShadow: true,
			StateKey:      "pet",
			Content:       ui.View(p.view),
		}
		// 沒有記住的位置時，放在主螢幕右下角。
		wa := mygo.Screen.PrimaryDisplay().WorkArea
		opts.Position = &mygo.Point{X: wa.X + wa.Width - winW - 24, Y: wa.Y + wa.Height - winH}

		win := mygo.NewWindow(opts)
		p.attach(win)

		if err := serve(addr, func(s State, u *[]Usage) {
			win.Update(func() {
				if u != nil {
					p.usage.Set(u)
				}
				p.report(s)
				if u != nil {
					p.checkBalance(*u)
				}
			})
		}); err != nil {
			log.Printf("本機通訊無法啟動（%s）：%v", addr, err)
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
