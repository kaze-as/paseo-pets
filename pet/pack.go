package main

import (
	"maps"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/egoist/mygo"
)

// miniSize 是小桌寵的寬度。
const miniSize = 300

// herd 管主桌寵以外的小桌寵：每個 Paseo agent 一隻，另加右鍵手動新增的。
type herd struct {
	main   *pet
	agents map[string]*pet // agent id → 小桌寵
	closed map[string]bool // 使用者手動關掉的 agent，不再自動開
	manual []*pet
	states map[string]State // 上次收到的各 agent 狀態；nil 表示還沒同步過
}

var pack = &herd{agents: map[string]*pet{}, closed: map[string]bool{}}

// 只有工作或等待確認能叫出小桌寵。重送結果時沿用原倒數，避免延長或重新開窗。
func miniLifetime(st State, current *pet) (duration time.Duration, refresh bool) {
	switch st {
	case Working, Waiting:
		return staleAfter, true
	case Done, Failed:
		if current == nil || st == current.reported {
			return 0, false
		}
		if st == Done {
			return 10 * time.Second, true
		}
		return 30 * time.Second, true
	}
	return 0, true
}

// 自動關閉不記入手動關閉清單，下次工作可重新出現。
func (h *herd) closeAgent(id string) {
	if p := h.agents[id]; p != nil {
		delete(h.agents, id)
		p.close()
	}
}

// sync 依插件送來的 agent 清單開關小桌寵並更新各自狀態；清單沒有的（已歸檔）就關掉。
// 狀態有變的 agent 會說一句台詞（剛啟動的第一次同步不說，免得一口氣念一堆）。
func (h *herd) sync(agents map[string]State) {
	changed := map[string]State{}
	if h.states != nil {
		for id, st := range agents {
			prev, ok := h.states[id]
			if !ok {
				prev = Idle
			}
			if st != prev {
				changed[id] = st
			}
		}
	}
	h.states = maps.Clone(agents)
	if h.states == nil {
		h.states = map[string]State{}
	}
	defer h.announceAgents(changed)

	for id := range h.agents {
		if _, ok := agents[id]; !ok {
			h.closeAgent(id)
		}
	}
	for id := range h.closed {
		if _, ok := agents[id]; !ok {
			delete(h.closed, id)
		}
	}
	for id, st := range agents {
		if h.closed[id] {
			continue
		}
		p := h.agents[id]
		lifetime, refresh := miniLifetime(st, p)
		if !refresh {
			continue
		}
		if lifetime == 0 {
			h.closeAgent(id)
			continue
		}
		if p == nil {
			p = h.newMini()
			p.agentID = id
			h.agents[id] = p
		}
		p.expireAfter(lifetime, h.main.win.Update, func() { h.closeAgent(id) })
		p.report(st)
	}
}

// all 是畫面上所有桌寵，含主桌寵。
func (h *herd) all() []*pet {
	pets := append([]*pet{h.main}, h.manual...)
	for _, p := range h.agents {
		pets = append(pets, p)
	}
	return pets
}

// addManual 右鍵「新增桌寵」：多一隻自由活動的小桌寵，數量記在設定裡。
func (h *herd) addManual() {
	h.manual = append(h.manual, h.newMini())
}

// remove 右鍵「關閉這隻」。
func (h *herd) remove(p *pet) {
	if p.agentID != "" {
		h.closed[p.agentID] = true
		delete(h.agents, p.agentID)
	} else {
		h.manual = slices.DeleteFunc(h.manual, func(q *pet) bool { return q == p })
		h.saveCount()
	}
	p.close()
}

// removeAll 右鍵「關閉所有小桌寵」：手動新增的全關，agent 的也關掉且不再自動開（直到該 agent 歸檔）。
func (h *herd) removeAll() {
	for id, p := range h.agents {
		h.closed[id] = true
		p.close()
	}
	clear(h.agents)
	for _, p := range h.manual {
		p.close()
	}
	h.manual = nil
	h.saveCount()
}

// count 是小桌寵數量。
func (h *herd) count() int { return len(h.agents) + len(h.manual) }

func (h *herd) saveCount() {
	h.main.cfg.ExtraPets = len(h.manual)
	saveConfig(h.main.cfg)
}

// newMini 在主桌寵所在螢幕的底部隨機位置開一隻小桌寵，設定沿用主桌寵但不碎碎念、不播額度。
func (h *herd) newMini() *pet {
	cfg := h.main.cfg
	cfg.Size = miniSize
	cfg.Chat.Murmur = false
	cfg.Usage = UsageManual
	cfg.Balance = nil
	p := newPetWith(cfg)
	p.mini = true
	wa := workAreaFor(h.main.win.Bounds())
	c := p.lay.char
	x := wa.X - c.X + rand.IntN(max(wa.Width-c.Width, 1))
	p.open(&mygo.Point{X: x, Y: wa.Y + wa.Height - p.lay.feet()}, "")
	return p
}
