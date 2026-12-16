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

// staleAfter：這麼久沒收到狀態就回到閒置。插件每 30 秒重送一次。
const staleAfter = 90 * time.Second

type pet struct {
	win      *mygo.Window
	cfg      Config
	lay      layout
	mini     bool   // 小桌寵：只有拖曳甩拋、點擊反應、自主走路與狀態動畫
	agentID  string // 小桌寵跟隨的 agent；空的是手動新增的
	clip     *ui.Signal[*ui.VideoPlayer]
	clipName string
	mirrored *ui.Signal[bool] // 素材預設面向左；面向右時水平翻轉
	size     *ui.Signal[int]  // 目前寬度，改大小時重畫

	reported State // 插件最後回報的狀態
	settled  bool  // 完成／失敗動畫已播完
	dragging bool
	expiry   *time.Timer
	grab     *grab   // 正在按住角色
	flight   *flight // 甩出去還在飛
	squash   *ui.Signal[squash]
	pokeSeq  int // 點擊壓扁動畫的序號；新的點擊、抓起或飛行會讓舊的作廢

	usage      *ui.Signal[*[]Usage] // nil 表示還沒收到
	bubble     *ui.Signal[bool]     // 是否顯示額度泡泡
	usageShown bool                 // 右鍵「顯示額度」後暫時顯示
	usageHide  *time.Timer
	note       *ui.Signal[petNote]
	noteSeq    int // 讓較晚回來的查詢或語音沿用正確的泡泡
	reply      *mygo.Window
	replyBelow *ui.Signal[bool]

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
	p := newPetWith(loadConfig())
	p.chat = loadChat()
	return p
}

func newPetWith(cfg Config) *pet {
	return &pet{
		cfg:        cfg,
		lay:        newLayout(cfg.Size),
		clip:       ui.NewSignal[*ui.VideoPlayer](nil),
		mirrored:   ui.NewSignal(false),
		size:       ui.NewSignal(0),
		squash:     ui.NewSignal(squash{}),
		usage:      ui.NewSignal[*[]Usage](nil),
		bubble:     ui.NewSignal(false),
		note:       ui.NewSignalFunc(petNote{}, nil),
		replyBelow: ui.NewSignal(false),
		reported:   Idle,
		chatVer:    ui.NewSignal(0),

		balanceTier: -1,
	}
}

// open 開桌寵視窗；stateKey 非空時記住位置（只有主桌寵）。
func (p *pet) open(pos *mygo.Point, stateKey string) {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title: "Pets", Width: p.lay.w, Height: p.lay.h, Position: pos,
		Frameless: true, Transparent: true, AlwaysOnTop: p.cfg.AlwaysOnTop, SkipTaskbar: true,
		Hidden:        hidden,
		DisableResize: true, DisableShadow: true,
		StateKey: stateKey,
		Content:  ui.View(p.view),
	})
	p.win = win
	win.OnMove(p.refreshReply)
	win.OnResize(p.refreshReply)
	p.applySize()
	p.updateBubble()
	p.render()
	if !p.mini {
		os.MkdirAll(stickerDir(), 0o755)
		p.scheduleMurmur()
	}
}

// close 收起小桌寵並停掉它的計時。
func (p *pet) close() {
	p.restSeq++ // 作廢發呆計時
	p.stopWalk()
	p.stopFlight()
	if p.grab != nil {
		close(p.grab.done)
		p.grab = nil
	}
	if p.expiry != nil {
		p.expiry.Stop()
		p.expiry = nil
	}
	if p.usageHide != nil {
		p.usageHide.Stop()
		p.usageHide = nil
	}
	p.noteSeq++ // 作廢還在等的語音計時
	if player := p.clip.Peek(); player != nil {
		p.clip.Set(nil)
		player.Close()
	}
	if p.reply != nil {
		p.reply.Close()
	}
	p.win.Close()
}

// expireAfter 在 UI 執行緒檢查計時器，避免已排隊的舊回呼關掉新工作。
func (p *pet) expireAfter(d time.Duration, post func(func()), expire func()) {
	if p.expiry != nil {
		p.expiry.Stop()
	}
	var timer *time.Timer
	timer = time.AfterFunc(d, func() {
		post(func() {
			if p.expiry == timer {
				p.expiry = nil
				expire()
			}
		})
	})
	p.expiry = timer
}

// report 套用插件送來的狀態（在 UI 執行緒呼叫）。
func (p *pet) report(st State) {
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
	// 內建素材只循環懸空片段（約 1.47～6.4 秒）。
	if name == clipDrag && isBuiltinClip(name, data) {
		d.(*webpAnim).trim(22, 96)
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
	r := p.cfg.Rest
	d := time.Duration((r.Min + rand.Float64()*(r.Max-r.Min)) * float64(time.Second))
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
		total += k.weight
	}
	if total > 0 {
		r := rand.IntN(total)
		for _, k := range kinds {
			if r -= k.weight; r < 0 {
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
	w := planWalk(p.win, p.lay, act.params(p.cfg.Moves.Default), p.mirrored.Peek())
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
	l := newLayout(p.cfg.Size)
	p.cfg.Size, p.lay = l.w, l
	x, y := p.win.Position()
	if w, h := p.win.Size(); w != l.w || h != l.h {
		p.stopWalk()
		p.stopFlight()
		x += (w - l.w) / 2
		y += newLayout(w).feet() - l.feet()
		p.win.SetSize(l.w, l.h)
	}
	wa := workAreaFor(mygo.Rectangle{X: x, Y: y, Width: l.w, Height: l.h})
	y = min(y, wa.Y+wa.Height-l.feet())
	p.win.SetPosition(x, y)
	p.win.SetInputRegion([]mygo.Rectangle{l.char})
	p.size.Set(l.w)
}

// reload 重新讀設定並從待機重新開始。
func (p *pet) reload() {
	p.cfg = loadConfig()
	setTopMost(p.cfg.AlwaysOnTop)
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
			c.Post(func() {
				if p.clip.Peek() == cp { // 關窗或換片後，忽略上一段的結束通知
					p.onEnded()
				}
			})
		}
	})
	sq := p.squash.Get()
	dir := 1.0
	if p.mirrored.Get() {
		dir = -1
	}
	// 以角色腳底中央為基準壓扁，撞地時腳不會離地。
	l := p.lay
	ox := float32(l.char.X+l.char.Width/2) / float32(l.w)
	oy := float32(l.feet()-bubbleH) / float32(l.clipH)
	ui.Video(cp).Fit(ui.Contain).Style(s.Width(l.w), s.Height(l.clipH),
		s.Origin(ox, oy), s.ScaleX(float32(dir*(1+sq.x))), s.ScaleY(float32(1+sq.y))).
		OnPointer(p.onPointer).
		ContextMenu(func(m *ui.Menu) {
			// 小桌寵的設定是主桌寵的複本，不能存檔，所以只給新增與關閉。
			m.Item("新增桌寵").OnClick(func() {
				pack.addManual()
				pack.saveCount()
			})
			if n := pack.count(); n > 0 {
				m.Item(fmt.Sprintf("關閉所有小桌寵（%d）", n)).OnClick(pack.removeAll)
			}
			if p.mini {
				m.Item("關閉這隻").OnClick(func() { pack.remove(p) })
				return
			}
			m.Separator()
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
			m.Item("取名…（" + p.cfg.Name + "）").OnClick(p.openRename)
			m.Item("自主活動").Checked(p.cfg.Autonomous).OnClick(func() { p.setAutonomous(!p.cfg.Autonomous) })
			m.Item("自主活動頻率…").OnClick(p.openSettings)
			m.Item("對話設定…").OnClick(p.openChatSettings)
			m.Submenu("大小", func(m *ui.Menu) {
				for _, o := range sizeOptions {
					m.Item(fmt.Sprintf("%s（%d px）", o.label, o.width)).Radio(l.w == o.width).OnClick(func() { p.setPetSize(o.width) })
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
			m.Item("置頂").Checked(p.cfg.AlwaysOnTop).OnClick(func() { setTopMost(!p.cfg.AlwaysOnTop) })
			m.Item("隱藏桌寵（從托盤叫回）").OnClick(func() { setHidden(true) })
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
