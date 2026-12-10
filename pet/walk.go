package main

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// fallbackClipLen：動畫長度還沒讀到時的估計值（素材都是 10 秒）。
const fallbackClipLen = 10040 * time.Millisecond

// walk 在走路動畫播放期間，把視窗從 fromX 平移到 toX。
type walk struct {
	fromX, toX, y int
	lead, tail    time.Duration
	lastX         int
	done          chan struct{}
}

// planWalk 依方向與螢幕邊界規劃一段路；走不到最短距離時回傳 nil。
func planWalk(win *mygo.Window, prm MoveParams, facingRight bool) *walk {
	b := win.Bounds()
	wa := workAreaFor(b)
	// 邊界以角色本身計算，不是整個視窗。
	minX := float64(wa.X) + prm.Margin - float64(character.X)
	maxX := float64(wa.X+wa.Width) - prm.Margin - float64(character.X+character.Width)
	dir := -1.0
	if facingRight {
		dir = 1
	}
	// 距離以預設大小為準，跟著桌寵大小縮放。
	k := sizeScale()
	dist := (prm.MinDist + rand.Float64()*(prm.MaxDist-prm.MinDist)) * k
	to := math.Max(minX, math.Min(maxX, float64(b.X)+dir*dist))
	if math.Abs(to-float64(b.X)) < math.Max(prm.MinDist*k, 1) {
		return nil
	}
	return &walk{
		fromX: b.X, toX: int(math.Round(to)), y: b.Y, lastX: b.X,
		lead: time.Duration(prm.LeadSec * float64(time.Second)),
		tail: time.Duration(prm.TailSec * float64(time.Second)),
		done: make(chan struct{}),
	}
}

func workAreaFor(b mygo.Rectangle) mygo.Rectangle {
	cx, cy := b.X+b.Width/2, b.Y+b.Height/2
	for _, d := range mygo.Screen.Displays() {
		a := d.WorkArea
		if cx >= a.X && cx < a.X+a.Width && cy >= a.Y && cy < a.Y+a.Height {
			return a
		}
	}
	return mygo.Screen.PrimaryDisplay().WorkArea
}

// run 依動畫播放進度移動視窗，直到 stop 或走完。
func (w *walk) run(win *mygo.Window, cp *ui.VideoPlayer) {
	go func() {
		t := time.NewTicker(16 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-w.done:
				return
			case <-t.C:
				win.Update(func() { w.step(win, cp) })
			}
		}
	}()
}

func (w *walk) step(win *mygo.Window, cp *ui.VideoPlayer) {
	select {
	case <-w.done:
		return
	default:
	}
	length := cp.Duration()
	if length <= 0 {
		length = fallbackClipLen
	}
	travel := max(length-w.lead-w.tail, 100*time.Millisecond)
	ratio := float64(cp.Position()-w.lead) / float64(travel)
	ratio = math.Max(0, math.Min(1, ratio))
	x := w.fromX + int(math.Round(float64(w.toX-w.fromX)*ratio))
	if x != w.lastX {
		w.lastX = x
		win.SetPosition(x, w.y)
	}
	if ratio >= 1 {
		w.stop()
	}
}

func (w *walk) stop() {
	select {
	case <-w.done:
	default:
		close(w.done)
	}
}
