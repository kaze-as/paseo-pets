package main

import (
	"embed"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"slices"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed clips/*.webp
var clipFS embed.FS

// 固定用途的動畫；想換素材就在 clips 資料夾放同名檔案。
const (
	clipIdle = "待机呼吸休闲"
	clipDrag = "被鼠标拖拽悬空反馈"
	clipSnow = "堆雪人"
)

// sleepPhase 是右鍵「睡覺」的進度。
type sleepPhase int

const (
	awake  sleepPhase = iota
	dozing            // 播入睡動畫
	asleep            // 循環睡覺動畫
	waking            // 播起床動畫
)

// State 是插件回報的彙整狀態。
type State string

const (
	Idle    State = "idle"
	Working State = "working"
	Waiting State = "waiting"
	Done    State = "done"
	Failed  State = "failed"
)

func (s State) valid() bool {
	switch s {
	case Idle, Working, Waiting, Done, Failed:
		return true
	}
	return false
}

// staleAfter：這麼久沒收到狀態就回到閒置。插件每 30 秒重送一次。
const staleAfter = 90 * time.Second

type pet struct {
	win      *mygo.Window
	cfg      Config
	clip     *ui.Signal[*ui.VideoPlayer]
	clipName string
	mirrored *ui.Signal[bool] // 素材預設面向左；面向右時水平翻轉
	size     *ui.Signal[int]  // 目前寬度，改大小時重畫

	reported State // 插件最後回報的狀態
	settled  bool  // 完成／失敗動畫已播完
	dragging bool
	stale    *time.Timer
	grab     *grab   // 正在按住角色
	flight   *flight // 甩出去還在飛
	squash   *ui.Signal[squash]

	usage      *ui.Signal[*[]Usage] // nil 表示還沒收到
	bubble     *ui.Signal[bool]     // 是否顯示額度泡泡
	usageShown bool                 // 右鍵「顯示額度」後暫時顯示
	usageHide  *time.Timer
	note       *ui.Signal[string] // 不是空字串時泡泡改顯示這段文字（天氣），一行一列
	noteSeq    int                // 每次右鍵顯示都加一，舊的天氣查詢回來就丟掉

	balanceTier int       // 上次的額度檔位，-1 表示還沒有
	balanceDue  bool      // 有額度動畫等著播
	balanceAt   time.Time // 上次播額度動畫的時間

	roaming  bool  // 正在播閒置時的隨機動畫
	walk     *walk // 正在走路
	reacting bool  // 正在播點擊或撞擊反應
	restSeq  int   // 每次開始發呆都加一，過期的發呆計時就作廢
	sleep    sleepPhase

	settings *mygo.Window // 開著的設定視窗
	nameWin  *mygo.Window // 開著的取名視窗
	// chatSettings 是開著的對話設定視窗。
	chatSettings *mygo.Window

	chat         []chatMsg       // 對話紀錄
	chatVer      *ui.Signal[int] // 對話紀錄或忙碌狀態變了就加一，讓對話視窗重畫
	chatBusy     bool            // 正在等模型回話
	chatWin      *mygo.Window    // 開著的對話視窗
	murmurSeq    int
	murmurTimer  *time.Timer
	murmurFailed bool
}

func newPet() *pet {
	return &pet{
		cfg:      loadConfig(),
		clip:     ui.NewSignal[*ui.VideoPlayer](nil),
		mirrored: ui.NewSignal(false),
		size:     ui.NewSignal(0),
		squash:   ui.NewSignal(squash{}),
		usage:    ui.NewSignal[*[]Usage](nil),
		bubble:   ui.NewSignal(false),
		note:     ui.NewSignal(""),
		reported: Idle,
		chat:     loadChat(),
		chatVer:  ui.NewSignal(0),

		balanceTier: -1,
	}
}

func (p *pet) attach(win *mygo.Window) {
	p.win = win
	if err := os.MkdirAll(stickerDir(), 0o755); err != nil {
		log.Printf("無法建立貼圖資料夾：%v", err)
	}
	p.applySize()
	p.updateBubble()
	p.render()
	p.scheduleMurmur()
}

// report 套用插件送來的狀態（在 UI 執行緒呼叫）。
func (p *pet) report(st State) {
	if p.stale != nil {
		p.stale.Stop()
	}
	p.stale = time.AfterFunc(staleAfter, func() { p.win.Update(func() { p.report(Idle) }) })

	if st == p.reported {
		return // 定期同步，不重播
	}
	p.reported = st
	p.settled = false
	p.reacting = false
	p.render()
}

// idle：醒著、沒在播工作狀態，可以自由活動。
func (p *pet) idle() bool {
	return p.sleep == awake && (p.reported == Idle || ((p.reported == Done || p.reported == Failed) && p.settled))
}

// render 依目前狀態選擇片段。
func (p *pet) render() {
	switch {
	case p.dragging || (p.flight != nil && !p.flight.landed):
		p.roaming = false
		p.reacting = false
		p.play(clipDrag, true)
	case p.reacting:
		// 點擊反應播完再說
	case p.sleep != awake:
		p.stopWalk()
		p.roaming = false
		p.playSleep()
	case !p.idle():
		p.stopWalk()
		p.roaming = false
		if !slices.Contains(p.cfg.States[p.reported], p.clipName) {
			p.playState()
		}
	case !p.roaming:
		// 剛回到閒置：先發呆，之後隨機做動作。
		p.roaming = true
		p.next()
	}
}

// play 換片段；已在播同一段時不重來。
func (p *pet) play(name string, loop bool) {
	if name != p.clipName {
		p.start(name, loop)
	}
}

// start 從頭播放片段，找不到時回傳 false。
func (p *pet) start(name string, loop bool) bool {
	data, err := readClip(name)
	if err != nil {
		log.Printf("找不到動畫 %s：%v", name, err)
		return false
	}
	d, err := newClipDecoder(data)
	if err != nil {
		log.Printf("動畫 %s 解碼失敗：%v", name, err)
		return false
	}
	np, err := ui.NewVideoPlayer(d)
	if err != nil {
		log.Printf("動畫 %s 無法播放：%v", name, err)
		return false
	}
	np.SetLoop(loop)
	old := p.clip.Peek()
	p.clipName = name
	p.clip.Set(np)
	if old != nil {
		old.Close()
	}
	return true
}

// onEnded：一次性的片段播完後決定下一段。
func (p *pet) onEnded() {
	switch {
	case p.reacting:
		p.reacting = false
		if p.roaming && p.idle() {
			p.next()
		} else {
			p.render()
		}
	case p.sleep == dozing:
		p.sleep = asleep
		p.render()
	case p.sleep == waking:
		p.sleep = awake
		p.render()
	case p.sleep == asleep:
		p.startAny(p.cfg.Sleep.Loop, len(p.cfg.Sleep.Loop) == 1)
	case !p.idle():
		if p.reported == Done || p.reported == Failed {
			p.settled = true
			p.render()
		} else {
			p.playState() // 多段工作動畫一段接一段
		}
	case p.roaming:
		if slices.Contains(p.cfg.Turn, p.clipName) {
			p.mirrored.Set(!p.mirrored.Peek())
		}
		p.stopWalk()
		p.next()
	}
}

// next 先原地發呆一陣子（Rest），時間到再做一個動作。
func (p *pet) next() {
	if p.playBalance() {
		return
	}
	p.restSeq++
	p.start(clipIdle, true)
	if !p.cfg.Autonomous {
		return
	}
	lo, hi := max(p.cfg.Rest.Min, 0), max(p.cfg.Rest.Max, 0)
	if lo > hi {
		lo, hi = hi, lo
	}
	d := time.Duration((lo + rand.Float64()*(hi-lo)) * float64(time.Second))
	seq := p.restSeq
	time.AfterFunc(d, func() {
		p.win.Update(func() {
			// 期間被拖、點、狀態改變或重設，就不算數。
			if seq == p.restSeq && p.roaming && !p.reacting && p.walk == nil && p.clipName == clipIdle && p.idle() {
				p.act()
			}
		})
	})
}

// act 依權重抽轉身、走路或一個分類；抽不到或播不了就繼續發呆。
func (p *pet) act() {
	type kind struct {
		weight int
		run    func() bool
	}
	kinds := []kind{{p.cfg.Weights.Turn, p.turn}, {p.cfg.Weights.Move, p.move}}
	for _, c := range p.cfg.Categories {
		if c.NoMirror && p.mirrored.Peek() {
			continue // 有文字，翻轉會變鏡像字
		}
		kinds = append(kinds, kind{c.Weight, func() bool { return p.startAny(c.Actions, false) }})
	}
	total := 0
	for _, k := range kinds {
		total += max(k.weight, 0)
	}
	if total > 0 {
		r := rand.IntN(total)
		for _, k := range kinds {
			if r -= max(k.weight, 0); r < 0 {
				if k.run() {
					return
				}
				break
			}
		}
	}
	p.next()
}

// startAny 隨機播一段，盡量不連續重複。
func (p *pet) startAny(names []string, loop bool) bool {
	if len(names) == 0 {
		return false
	}
	i := rand.IntN(len(names))
	if len(names) > 1 && names[i] == p.clipName {
		i = (i + 1 + rand.IntN(len(names)-1)) % len(names)
	}
	return p.start(names[i], loop)
}

// playState 播插件回報狀態的動畫；沒設定就待機。
func (p *pet) playState() {
	names := p.cfg.States[p.reported]
	once := p.reported == Done || p.reported == Failed
	if p.startAny(names, !once && len(names) == 1) {
		return
	}
	if once {
		p.settled = true
		p.render()
	} else {
		p.play(clipIdle, true)
	}
}

// goSleep 右鍵「睡覺」：入睡 → 循環睡覺，期間不自主活動、不自動碎碎念。
func (p *pet) goSleep() {
	if p.sleep != awake || len(p.cfg.Sleep.Loop) == 0 {
		return
	}
	p.stopWalk()
	p.roaming = false
	p.reacting = false
	p.sleep = dozing
	if !p.startAny(p.cfg.Sleep.Start, false) {
		p.sleep = asleep
	}
	p.render()
}

// wake 叫醒：播起床動畫，播完回到平常。
func (p *pet) wake() {
	if p.sleep != dozing && p.sleep != asleep {
		return
	}
	p.sleep = waking
	if !p.startAny(p.cfg.Sleep.End, false) {
		p.sleep = awake
	}
	p.render()
}

// playSleep 確保播著目前睡覺階段的動畫（例如被拖完放下後）。
func (p *pet) playSleep() {
	sl := p.cfg.Sleep
	switch {
	case p.sleep == dozing && slices.Contains(sl.Start, p.clipName),
		p.sleep == waking && slices.Contains(sl.End, p.clipName),
		p.sleep == asleep && slices.Contains(sl.Loop, p.clipName):
		return
	case p.sleep == waking:
		p.sleep = awake
		p.render()
	default:
		p.sleep = asleep
		if !p.startAny(sl.Loop, len(sl.Loop) == 1) {
			p.sleep = awake
			p.render()
		}
	}
}

func (p *pet) turn() bool { return p.startAny(p.cfg.Turn, false) }

// move 朝目前方向走一段；走不動（貼邊）就轉身。
func (p *pet) move() bool {
	acts := p.cfg.Moves.Actions
	if len(acts) == 0 {
		return false
	}
	act := acts[rand.IntN(len(acts))]
	w := planWalk(p.win, act.params(p.cfg.Moves.Default), p.mirrored.Peek())
	if w == nil {
		return p.turn()
	}
	if !p.start(act.Clip, false) {
		return false
	}
	p.walk = w
	w.run(p.win, p.clip.Peek())
	return true
}

// react 播一段點擊反應，播完回到原本的狀態。
func (p *pet) react() {
	if p.sleep != awake {
		p.wake() // 點一下叫醒
		return
	}
	if p.reacting || len(p.cfg.Clicks) == 0 {
		return
	}
	p.stopWalk()
	p.reacting = p.startAny(p.cfg.Clicks, false)
}

func (p *pet) stopWalk() {
	if p.walk != nil {
		p.walk.stop()
		p.walk = nil
	}
}

func (p *pet) setAutonomous(on bool) {
	p.cfg.Autonomous = on
	saveConfig(p.cfg)
	p.reload()
}

// setPetSize 改桌寵寬度並存檔。
func (p *pet) setPetSize(w int) {
	p.cfg.Size = w
	saveConfig(p.cfg)
	p.applySize()
}

// applySize 依設定調整視窗大小，腳底維持在畫面同一處；也把跑到工作區外的角色拉回來。
// 視窗狀態會記住上次的尺寸，所以啟動時也要呼叫。
func (p *pet) applySize() {
	p.cfg.Size = setSize(p.cfg.Size)
	x, y := p.win.Position()
	if w, h := p.win.Size(); w != winW || h != winH {
		p.stopWalk()
		p.stopFlight()
		x += (w - winW) / 2
		y += feetY(w) - feetY(winW)
		p.win.SetSize(winW, winH)
	}
	wa := workAreaFor(mygo.Rectangle{X: x, Y: y, Width: winW, Height: winH})
	y = min(y, wa.Y+wa.Height-character.Y-character.Height)
	p.win.SetPosition(x, y)
	p.win.SetInputRegion([]mygo.Rectangle{character})
	p.size.Set(winW)
}

// reload 重新讀設定並從待機重新開始。
func (p *pet) reload() {
	p.cfg = loadConfig()
	p.applySize()
	clear(stickerCache)
	p.updateBubble()
	p.scheduleMurmur()
	p.stopWalk()
	if p.roaming {
		p.roaming = false
		p.render()
	}
}

func (p *pet) view() {
	c := ui.Current()
	c.Root().Style(s.Background(s.Transparent))
	ui.Dynamic(func() {
		p.size.Get() // 改大小時整個重畫
		p.bubbleView()
		ui.Dynamic(func() { p.clipView(c) })
	})
}

func (p *pet) clipView(c *ui.Context) {
	cp := p.clip.Get()
	if cp == nil {
		return
	}
	ui.Effect(func() {
		if cp.Ended() {
			c.Post(p.onEnded)
		}
	})
	sq := p.squash.Get()
	dir := 1.0
	if p.mirrored.Get() {
		dir = -1
	}
	// 以角色腳底中央為基準壓扁，撞地時腳不會離地。
	ox := float32(character.X+character.Width/2) / float32(winW)
	oy := float32(character.Y-bubbleH+character.Height) / float32(clipH)
	ui.Video(cp).Fit(ui.Contain).Style(s.Width(winW), s.Height(clipH),
		s.Origin(ox, oy), s.ScaleX(float32(dir*(1+sq.x))), s.ScaleY(float32(1+sq.y))).
		OnPointer(p.onPointer).
		ContextMenu(func(m *ui.Menu) {
			m.Item("顯示額度").OnClick(p.showUsage)
			m.Item("查詢天氣").OnClick(p.showWeather)
			m.Item("碎碎念").OnClick(func() { p.murmur(true) })
			m.Item("對話…").OnClick(p.openChat)
			if len(p.cfg.Sleep.Loop) > 0 {
				if p.sleep == awake {
					m.Item("睡覺").OnClick(p.goSleep)
				} else {
					m.Item("叫醒").OnClick(p.wake)
				}
			}
			m.Separator()
			m.Item("取名…（" + p.name() + "）").OnClick(p.openRename)
			m.Item("自主活動").Checked(p.cfg.Autonomous).OnClick(func() { p.setAutonomous(!p.cfg.Autonomous) })
			m.Item("自主活動頻率…").OnClick(p.openSettings)
			m.Item("對話設定…").OnClick(p.openChatSettings)
			m.Submenu("大小", func(m *ui.Menu) {
				for _, o := range sizeOptions {
					m.Item(fmt.Sprintf("%s（%d px）", o.label, o.width)).Radio(winW == o.width).OnClick(func() { p.setPetSize(o.width) })
				}
			})
			m.Item("甩拋").Checked(p.cfg.Physics.Throw).OnClick(func() {
				p.cfg.Physics.Throw = !p.cfg.Physics.Throw
				saveConfig(p.cfg)
			})
			m.Item("自動碎碎念").Checked(p.cfg.Chat.Murmur).OnClick(func() {
				p.cfg.Chat.Murmur = !p.cfg.Chat.Murmur
				saveConfig(p.cfg)
				p.scheduleMurmur()
			})
			m.Item("念出來").Checked(p.cfg.Chat.Speak).OnClick(func() {
				p.cfg.Chat.Speak = !p.cfg.Chat.Speak
				saveConfig(p.cfg)
			})
			m.Item("點擊音效").Checked(p.cfg.ClickSound).OnClick(func() {
				p.cfg.ClickSound = !p.cfg.ClickSound
				saveConfig(p.cfg)
			})
			m.Item("常駐顯示額度").Checked(p.cfg.Usage == UsageAlways).OnClick(func() {
				if p.cfg.Usage == UsageAlways {
					p.cfg.Usage = UsageManual
				} else {
					p.cfg.Usage = UsageAlways
				}
				saveConfig(p.cfg)
				p.updateBubble()
			})
			m.Item("重新載入設定").OnClick(p.reload)
			m.Separator()
			m.Item("退出").OnClick(func() { mygo.App.Quit() })
		})
}

// sizeOptions 是右鍵「大小」的選項；其他寬度可在 config.json 的 size 設定。
var sizeOptions = []struct {
	label string
	width int
}{{"小", 300}, {"中", 400}, {"大", 500}, {"特大", 600}}
