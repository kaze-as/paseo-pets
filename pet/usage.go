package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Usage 是插件從 Paseo 讀到的一個帳號額度。
type Usage struct {
	Name    string        `json:"name"`
	Plan    string        `json:"plan"`
	Error   bool          `json:"error"`
	Windows []UsageWindow `json:"windows"`
}

type UsageWindow struct {
	Label    string  `json:"label"`
	UsedPct  float64 `json:"usedPct"`
	ResetsAt string  `json:"resetsAt"`
	Tone     string  `json:"tone"`
}

// 額度泡泡顯示方式：always 常駐，其他值只在右鍵「顯示額度」後顯示一陣子。
const (
	UsageManual = "manual"
	UsageAlways = "always"
)

// usageShowMin：右鍵「顯示額度」後泡泡至少顯示這麼久（沒播動畫時就是這麼久）。
const usageShowMin = 6 * time.Second

// maxUsageRows：泡泡區只放得下這麼多列。
const maxUsageRows = 3

var (
	bubbleBg   = s.RGBA(28, 28, 34, 0.86)
	textColor  = s.RGB(235, 235, 240)
	mutedColor = s.RGB(150, 150, 160)
)

func toneColor(tone string) s.Color {
	switch tone {
	case "ok":
		return s.RGB(120, 214, 140)
	case "warning":
		return s.RGB(255, 200, 90)
	case "danger":
		return s.RGB(255, 110, 110)
	}
	return textColor
}

// balanceTier 把已用百分比換成第幾段額度動畫：用完（100%）是最後一段，
// 其餘平均分給前面幾段（6 段時每 20% 一檔）。
func balanceTier(pct float64, n int) int {
	if n <= 1 || pct >= 100 {
		return n - 1
	}
	return min(int(max(pct, 0)/100*float64(n-1)), n-2)
}

// checkBalance 收到額度後，檔位變了或隔了 balanceEvery 秒就排一段額度動畫。
// 以所有帳號、所有視窗中用得最多的那個為準。
func (p *pet) checkBalance(list []Usage) {
	pct := maxUsedPct(list)
	n := len(p.cfg.Balance)
	if pct < 0 || n == 0 {
		return
	}
	tier := balanceTier(pct, n)
	every := time.Duration(p.cfg.BalanceEvery) * time.Second
	if tier != p.balanceTier || (every > 0 && time.Since(p.balanceAt) >= every) {
		p.balanceDue = true
	}
	p.balanceTier = tier
	if p.roaming && !p.reacting && p.walk == nil {
		p.playBalance()
	}
}

// playBalance 閒著時播排好的額度動畫；忙的話留到下次閒下來。
func (p *pet) playBalance() bool {
	if !p.balanceDue || p.reacting || !p.idle() || p.grab != nil || p.flight != nil ||
		p.balanceTier < 0 || p.balanceTier >= len(p.cfg.Balance) {
		return false
	}
	p.balanceDue = false
	p.balanceAt = time.Now()
	p.stopWalk()
	p.reacting = p.start(p.cfg.Balance[p.balanceTier], false)
	return p.reacting
}

// maxUsedPct 回傳所有帳號、所有視窗中用得最多的百分比；沒有資料回 -1。
func maxUsedPct(list []Usage) float64 {
	pct := -1.0
	for _, u := range list {
		if u.Error {
			continue
		}
		for _, w := range u.Windows {
			pct = max(pct, w.UsedPct)
		}
	}
	return pct
}

// showUsage 是右鍵「顯示額度」：顯示泡泡，並依目前用量播對應的額度動畫。
func (p *pet) showUsage() {
	d := usageShowMin
	if u := p.usage.Peek(); u != nil {
		if pct := maxUsedPct(*u); pct >= 0 && len(p.cfg.Balance) > 0 &&
			p.idle() && p.grab == nil && p.flight == nil {
			p.balanceTier = balanceTier(pct, len(p.cfg.Balance))
			p.balanceDue = true
			p.reacting = false // 打斷正在播的反應
			if p.playBalance() {
				d = max(d, p.clip.Peek().Duration())
			}
		}
	}
	p.noteSeq++
	p.note.Set(petNote{})
	p.popBubble(d)
}

// popBubble 顯示泡泡 d 這麼久，收起時清掉天氣文字。
func (p *pet) popBubble(d time.Duration) {
	p.usageShown = true
	p.updateBubble()
	if p.usageHide != nil {
		p.usageHide.Stop()
	}
	var timer *time.Timer
	timer = time.AfterFunc(d, func() {
		p.win.Update(func() {
			if p.usageHide != timer {
				return
			}
			p.usageShown = false
			p.note.Set(petNote{})
			p.updateBubble()
		})
	})
	p.usageHide = timer
}

// updateBubble 依設定、右鍵顯示與拖曳狀態決定是否顯示額度泡泡。
func (p *pet) updateBubble() {
	on := p.cfg.Usage == UsageAlways || p.usageShown
	p.bubble.Set(on && p.grab == nil && p.flight == nil)
	p.refreshReply()
}

// bubbleView 畫在角色頭頂上方的額度泡泡。
func (p *pet) bubbleView() {
	ui.Box().Style(s.Width(p.lay.w), s.Height(bubbleH), s.Justify(s.End), s.Align(s.Center), s.PaddingBottom(2)).
		Children(func() {
			ui.Dynamic(func() {
				if !p.bubble.Get() {
					return
				}
				list := p.usage.Get()
				note := p.note.Get()
				if note.speech {
					return
				}
				ui.Column().Style(s.Background(bubbleBg), s.Radius(8), s.PaddingX(8), s.PaddingY(4), s.Gap(1), s.MaxWidth(min(bubbleW, p.lay.w))).
					Children(func() {
						if note.text != "" {
							// 長句會換行，放不下的部分在對話視窗看得到。
							for i, line := range strings.Split(note.text, "\n") {
								weight := s.Regular
								if i == 0 {
									weight = s.Semibold
								}
								ui.Text(line).Style(s.FontSize(11), s.TextColor(textColor), s.FontWeight(weight), s.MaxLines(3))
							}
							return
						}
						if list == nil || *list == nil {
							usageText("等 agent 跑過一輪後顯示額度", mutedColor, false)
							return
						}
						if len(*list) == 0 {
							usageText("Paseo 沒有額度資料", mutedColor, false)
							return
						}
						for _, u := range (*list)[:min(len(*list), maxUsageRows)] {
							usageRow(u)
						}
					})
			})
		})
}

func usageRow(u Usage) {
	ui.Row().Style(s.Gap(6)).Children(func() {
		usageText(u.Name, textColor, true)
		if u.Error || len(u.Windows) == 0 {
			usageText("讀不到", mutedColor, false)
			return
		}
		for _, w := range u.Windows {
			usageText(fmt.Sprintf("%s %.0f%%", w.Label, w.UsedPct), toneColor(w.Tone), false)
		}
	})
}

func usageText(t string, c s.Color, bold bool) {
	weight := s.Regular
	if bold {
		weight = s.Semibold
	}
	ui.Text(t).Style(s.FontSize(11), s.TextColor(c), s.FontWeight(weight), s.NoWrap(true))
}
