package main

import (
	"math"
	"sync"
	"syscall"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	dragSlop      = 8.0                    // 按下後移動超過這距離才算拖曳，否則是點擊
	grabHold      = 250 * time.Millisecond // 原地按住超過這時間才換成被抓起的樣子
	clickHold     = 500 * time.Millisecond // 沒移動且在這時間內放開都算點擊
	pokeTime      = 0.2                    // 點擊壓扁回彈秒數
	pokeSquash    = 0.18                   // 點擊壓扁幅度
	minThrowSpeed = 250.0  // 放開時低於這速度就放哪停哪
	maxThrowSpeed = 5000.0 // 甩出速度上限
	squashSpeed   = 300.0  // 撞擊速度超過才壓扁
	stunSpeed     = 900.0  // 撞擊速度超過才播眩暈動畫
	restSpeed     = 60.0   // 落地反彈低於這速度就停在地上
	squashTime    = 0.18   // 壓扁回彈秒數
)

type sample struct {
	t    time.Time
	x, y float64
}

// grab 是一次左鍵按住（或手指按住）角色的過程。
type grab struct {
	offX, offY     float64 // 游標相對視窗左上角
	startX, startY float64
	pressedAt      time.Time
	moved          bool
	trail          []sample // 最近 100ms 的視窗位置，用來算甩出速度
	done           chan struct{}
}

// flight 是甩出後的飛行，直到落地停下。
type flight struct {
	x, y, vx, vy float64
	last         time.Time
	grounded     bool
	landed       bool
	stunned      bool // 撞得夠重，落地後播眩暈
	squash       squash
	squashLeft   float64
	done         chan struct{}
}

// squash 是水平與垂直方向的變形量，正值為拉寬／拉高。
type squash struct{ x, y float64 }

func cursor() (float64, float64) {
	c := mygo.Screen.CursorScreenPoint()
	return float64(c.X), float64(c.Y)
}

// 按住期間由程式自己輪詢游標與按鍵：視窗跟著游標移動時，
// 框架會漏掉後續的移動與放開事件。
var (
	user32           = syscall.NewLazyDLL("user32.dll")
	getAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

// buttonDown 回報滑鼠左右鍵是否有一顆按著（左右鍵互換時主鍵是實體右鍵）。
func buttonDown() bool {
	for _, vk := range []uintptr{0x01, 0x02} {
		if r, _, _ := getAsyncKeyState.Call(vk); r&0x8000 != 0 {
			return true
		}
	}
	return false
}

func (p *pet) onPointer(ev ui.PointerEvent) {
	if ev.Kind != ui.PointerPress || ev.Button != 0 || p.grab != nil {
		return
	}
	p.stopFlight()
	p.stopPoke()
	cx, cy := cursor()
	wx, wy := p.win.Position()
	g := &grab{offX: cx - float64(wx), offY: cy - float64(wy), startX: cx, startY: cy, pressedAt: time.Now(), done: make(chan struct{})}
	p.grab = g
	p.updateBubble()
	go func() {
		t := time.NewTicker(8 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-g.done:
				return
			case <-t.C:
				p.win.Update(func() {
					if p.grab == g {
						p.stepGrab(g)
					}
				})
			}
		}
	}()
}

// stepGrab 跟著游標移動視窗，放開時決定是點擊、放下還是甩出。
func (p *pet) stepGrab(g *grab) {
	cx, cy := cursor()
	if !buttonDown() {
		p.grab = nil
		p.updateBubble()
		close(g.done)
		// 沒移動又很快放開就是點擊（不論是否已顯示抓起的樣子），每次都要響。
		if !g.moved && time.Since(g.pressedAt) < clickHold {
			if p.dragging {
				p.dragging = false
				p.render()
			}
			p.playClick()
			p.poke()
			return
		}
		p.dragging = false
		vx, vy := g.velocity()
		if ph := p.cfg.Physics; ph.Throw && math.Hypot(vx, vy) >= minThrowSpeed {
			p.fling(vx*ph.ThrowPower, vy*ph.ThrowPower)
		} else {
			p.render()
		}
		return
	}
	if !g.moved {
		g.moved = math.Hypot(cx-g.startX, cy-g.startY) >= dragSlop
	}
	if !p.dragging {
		if !g.moved && time.Since(g.pressedAt) < grabHold {
			return
		}
		p.stopWalk()
		p.dragging = true
		p.render()
	}
	if !g.moved {
		return
	}
	x, y := cx-g.offX, cy-g.offY
	p.win.SetPosition(int(math.Round(x)), int(math.Round(y)))
	now := time.Now()
	g.trail = append(g.trail, sample{now, x, y})
	for len(g.trail) > 2 && now.Sub(g.trail[0].t) > 100*time.Millisecond {
		g.trail = g.trail[1:]
	}
}

// velocity 是放開前最後一小段的移動速度；停住一下才放開則為 0。
func (g *grab) velocity() (float64, float64) {
	if len(g.trail) < 2 {
		return 0, 0
	}
	a, b := g.trail[0], g.trail[len(g.trail)-1]
	dt := b.t.Sub(a.t).Seconds()
	if dt <= 0 || time.Since(b.t) > 80*time.Millisecond {
		return 0, 0
	}
	vx, vy := (b.x-a.x)/dt, (b.y-a.y)/dt
	if v := math.Hypot(vx, vy); v > maxThrowSpeed {
		vx, vy = vx*maxThrowSpeed/v, vy*maxThrowSpeed/v
	}
	return vx, vy
}

func (p *pet) fling(vx, vy float64) {
	p.pokeSeq++ // 被撞飛時中止點擊壓扁，改由飛行接手變形
	x, y := p.win.Position()
	f := &flight{x: float64(x), y: float64(y), vx: vx, vy: vy, last: time.Now(), done: make(chan struct{})}
	p.flight = f
	p.updateBubble()
	p.render()
	go func() {
		t := time.NewTicker(16 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-f.done:
				return
			case <-t.C:
				p.win.Update(func() {
					if p.flight == f {
						p.stepFlight(f)
					}
				})
			}
		}
	}()
}

func (p *pet) stopFlight() {
	if f := p.flight; f != nil {
		close(f.done)
		p.flight = nil
		p.updateBubble()
		p.squash.Set(squash{})
	}
}

// stepFlight 前進一格：重力、撞螢幕工作區邊緣反彈、落地摩擦。
func (p *pet) stepFlight(f *flight) {
	now := time.Now()
	dt := math.Min(now.Sub(f.last).Seconds(), 0.05)
	f.last = now
	ph := p.cfg.Physics

	if !f.landed {
		// 邊界以角色本身計算，不是整個視窗。
		wa := workAreaFor(mygo.Rectangle{X: int(f.x), Y: int(f.y), Width: p.lay.w, Height: p.lay.h})
		minX := float64(wa.X - p.lay.char.X)
		maxX := float64(wa.X + wa.Width - p.lay.char.X - p.lay.char.Width)
		minY := float64(wa.Y - p.lay.char.Y)
		maxY := float64(wa.Y + wa.Height - p.lay.char.Y - p.lay.char.Height)

		if !f.grounded {
			f.vy += ph.Gravity * dt
		}
		f.x += f.vx * dt
		f.y += f.vy * dt
		p.collide(f)

		if f.x < minX || f.x > maxX {
			f.x = math.Max(minX, math.Min(maxX, f.x))
			p.hit(f, math.Abs(f.vx), true)
			f.vx = -f.vx * ph.Restitution
		}
		if f.y < minY && ph.CeilingBounce {
			f.y = minY
			p.hit(f, math.Abs(f.vy), false)
			f.vy = -f.vy * ph.Restitution
		}
		if f.y >= maxY {
			f.y = maxY
			if f.vy > 0 {
				p.hit(f, f.vy, false)
				f.vy = -f.vy * ph.Restitution
			}
			if math.Abs(f.vy) < restSpeed {
				f.vy = 0
				f.grounded = true
			}
		}
		if f.grounded {
			f.vx *= math.Exp(-ph.GroundFriction * dt)
			if math.Abs(f.vx) < 20 {
				f.landed = true
			}
		}
		p.win.SetPosition(int(math.Round(f.x)), int(math.Round(f.y)))
	}

	if f.squashLeft > 0 {
		f.squashLeft = math.Max(0, f.squashLeft-dt)
		k := f.squashLeft / squashTime
		p.squash.Set(squash{f.squash.x * k, f.squash.y * k})
	}
	if f.landed && f.squashLeft == 0 {
		p.land(f)
	}
}

// body 是角色的碰撞圓：角色中心與半徑。
func (p *pet) body(x, y float64) (float64, float64, float64) {
	c := p.lay.char
	return x + float64(c.X+c.Width/2), y + float64(c.Y+c.Height/2), float64(c.Width) / 2
}

// collide 讓飛行中的桌寵撞到其他桌寵時互相彈開，依大小分配動量；被撞的會跟著飛出去。
func (p *pet) collide(f *flight) {
	ax, ay, ar := p.body(f.x, f.y)
	for _, q := range pack.all() {
		if q == p || q.grab != nil {
			continue
		}
		wx, wy := q.win.Position()
		qx, qy := float64(wx), float64(wy)
		if q.flight != nil {
			qx, qy = q.flight.x, q.flight.y
		}
		bx, by, br := q.body(qx, qy)
		dx, dy := bx-ax, by-ay
		d := math.Hypot(dx, dy)
		if d == 0 || d >= ar+br {
			continue
		}
		nx, ny := dx/d, dy/d
		var ux, uy float64
		if q.flight != nil {
			ux, uy = q.flight.vx, q.flight.vy
		}
		rel := (f.vx-ux)*nx + (f.vy-uy)*ny
		if rel <= 0 {
			continue // 已經在分開
		}
		ma, mb := ar*ar, br*br
		k := (1 + p.cfg.Physics.Restitution) * rel / (ma + mb)
		f.vx, f.vy = f.vx-k*mb*nx, f.vy-k*mb*ny
		ux, uy = ux+k*ma*nx, uy+k*ma*ny
		// 推開重疊的部分，免得黏在一起
		f.x, f.y = f.x-nx*(ar+br-d), f.y-ny*(ar+br-d)
		f.grounded = false
		wall := math.Abs(nx) > math.Abs(ny)
		p.hit(f, rel, wall)
		if q.flight == nil {
			q.stopWalk()
			q.fling(ux, uy)
		} else {
			q.flight.vx, q.flight.vy, q.flight.grounded, q.flight.landed = ux, uy, false, false
		}
		q.hit(q.flight, rel, wall)
	}
}

// hit 處理一次撞擊：壓扁（撞牆左右扁、撞地上下扁），撞得重就記下要暈。
func (p *pet) hit(f *flight, speed float64, wall bool) {
	if speed < squashSpeed {
		return
	}
	if speed >= stunSpeed {
		f.stunned = true
	}
	if !p.cfg.Physics.Squash {
		return
	}
	q := math.Min(0.25, speed/8000)
	if wall {
		f.squash = squash{-q, q}
	} else {
		f.squash = squash{q, -q}
	}
	f.squashLeft = squashTime
}

// poke 是點擊反應：先上下壓扁再回彈，播完才接點擊動畫。
func (p *pet) poke() {
	p.pokeSeq++
	seq := p.pokeSeq
	start := time.Now()
	done := make(chan struct{})
	var once sync.Once
	stop := func() { once.Do(func() { close(done) }) }
	go func() {
		t := time.NewTicker(16 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				p.win.Update(func() {
					if p.pokeSeq != seq { // 被新的點擊、抓起或飛行取代
						stop()
						return
					}
					k := time.Since(start).Seconds() / pokeTime
					if k >= 1 {
						p.pokeSeq++
						stop()
						p.squash.Set(squash{})
						p.react()
						return
					}
					// 半個正弦：壓下去再彈回原狀。
					q := pokeSquash * math.Sin(math.Pi*k)
					p.squash.Set(squash{q, -q})
				})
			}
		}
	}()
}

// stopPoke 中止還在播的點擊壓扁。
func (p *pet) stopPoke() {
	p.pokeSeq++
	if p.flight == nil {
		p.squash.Set(squash{})
	}
}

func (p *pet) land(f *flight) {
	p.stopFlight()
	if f.stunned {
		p.stopWalk()
		if p.reacting = p.startAny(p.cfg.Impacts, false); p.reacting {
			return
		}
	}
	p.render()
}
