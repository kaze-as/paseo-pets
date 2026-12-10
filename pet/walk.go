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

// walk 在走路動畫播放期間，把視窗從 from 平移到 to。
type walk struct {
	from, to, last mygo.Point
	lead, tail     time.Duration
	done           chan struct{}
}

// planWalk 依方向與螢幕邊界規劃一段路；走不到最短距離時回傳 nil。
func planWalk(win *mygo.Window, prm MoveParams, facingRight bool) *walk {
	b := win.Bounds()
	wa := workAreaFor(b)
	from := mygo.Point{X: b.X, Y: b.Y}
	// 邊界以角色本身計算，不是整個視窗。
	edgeX := wa.X - character.X
	edgeRight := wa.X + wa.Width - character.X - character.Width
	margin := int(prm.Margin)
	low := mygo.Point{X: max(edgeX, min(from.X, edgeX+margin)), Y: wa.Y - character.Y}
	high := mygo.Point{X: min(edgeRight, max(from.X, edgeRight-margin)), Y: wa.Y + wa.Height - character.Y - character.Height}
	forward := -1.0
	if facingRight {
		forward = 1
	}
	// 有水平分量的方向仍配合素材的朝向。
	directions := [][2]float64{{forward, 0}, {0, -1}, {0, 1}, {forward, -1}, {forward, 1}}
	k := sizeScale()
	dist := (prm.MinDist + rand.Float64()*(prm.MaxDist-prm.MinDist)) * k
	for _, i := range rand.Perm(len(directions)) {
		dir := directions[i]
		to, ok := walkTarget(from, low, high, dir[0], dir[1], dist, math.Max(prm.MinDist*k, 1))
		if ok {
			return &walk{
				from: from, to: to, last: from,
				lead: time.Duration(prm.LeadSec * float64(time.Second)),
				tail: time.Duration(prm.TailSec * float64(time.Second)),
				done: make(chan struct{}),
			}
		}
	}
	return nil
}

// walkTarget 在碰到第一條邊時縮短路程，讓斜向走路保持原來的方向。
func walkTarget(from, low, high mygo.Point, dx, dy, distance, minimum float64) (mygo.Point, bool) {
	length := math.Hypot(dx, dy)
	dx, dy = dx/length, dy/length
	limit := func(pos, lo, hi int, direction float64) {
		if direction > 0 {
			distance = min(distance, float64(hi-pos)/direction)
		} else if direction < 0 {
			distance = min(distance, float64(lo-pos)/direction)
		}
	}
	limit(from.X, low.X, high.X, dx)
	limit(from.Y, low.Y, high.Y, dy)
	if distance < minimum {
		return mygo.Point{}, false
	}
	return mygo.Point{X: from.X + int(math.Round(dx*distance)), Y: from.Y + int(math.Round(dy*distance))}, true
}

func walkPosition(from, to mygo.Point, ratio float64) mygo.Point {
	return mygo.Point{
		X: from.X + int(math.Round(float64(to.X-from.X)*ratio)),
		Y: from.Y + int(math.Round(float64(to.Y-from.Y)*ratio)),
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
	pos := walkPosition(w.from, w.to, ratio)
	if pos != w.last {
		w.last = pos
		win.SetPosition(pos.X, pos.Y)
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
