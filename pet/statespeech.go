package main

import "math/rand/v2"

// statePriority：同時有多個 agent 切換狀態時，主桌寵只念最重要的一句。
var statePriority = map[State]int{Working: 1, Done: 2, Failed: 3, Waiting: 4}

// lastStateLine 記住各狀態上次說的台詞，避免連續兩次同一句。
var lastStateLine = map[State]string{}

// pickLine 隨機抽一句，盡量不跟上一句相同。
func pickLine(lines []string, last string) string {
	switch len(lines) {
	case 0:
		return ""
	case 1:
		return lines[0]
	}
	for {
		if l := lines[rand.IntN(len(lines))]; l != last {
			return l
		}
	}
}

// stateLine 抽一句 st 狀態的台詞（以主桌寵的設定為準）；沒設定就回空字串。
func stateLine(st State) string {
	l := pickLine(pack.main.cfg.StateLines[st], lastStateLine[st])
	if l != "" {
		lastStateLine[st] = l
	}
	return l
}

// speaksStates：主桌寵醒著、念出來與念工作狀態都開著。
func (p *pet) speaksStates() bool {
	c := p.cfg.Chat
	return c.Speak && c.SpeakStates && p.sleep == awake
}

// announceState 用在沒有 agent 清單的舊版插件：主桌寵自己冒文字並念出來。
func (p *pet) announceState(st State) {
	if l := stateLine(st); l != "" {
		p.say(l, p.speaksStates())
	}
}

// announceAgents 處理 agent 狀態改變：有小桌寵的由它冒文字，主桌寵念最重要的一句；
// 小桌寵被手動關掉時改由主桌寵冒文字。
func (h *herd) announceAgents(changed map[string]State) {
	var best State
	var bestLine string
	bestOnMini := false
	for id, st := range changed {
		line := stateLine(st)
		if line == "" {
			continue
		}
		mini := h.agents[id]
		if mini != nil {
			mini.say(line, false)
		}
		if statePriority[best] < statePriority[st] {
			best, bestLine, bestOnMini = st, line, mini != nil
		}
	}
	if bestLine == "" {
		return
	}
	m := h.main
	switch {
	case !bestOnMini:
		m.say(bestLine, m.speaksStates())
	case m.speaksStates():
		speak(bestLine, m.cfg.Chat.Voice, m.cfg.Chat.Volume, nil)
	}
}
