package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// openSettings 開一個小視窗，輸入自主活動的發呆間隔與各類動作的比重。
func (p *pet) openSettings() {
	if p.settings != nil {
		p.settings.Focus()
		return
	}
	num := func(v float64) *ui.Signal[string] { return ui.NewSignal(strconv.FormatFloat(v, 'f', -1, 64)) }
	restMin, restMax := num(p.cfg.Rest.Min), num(p.cfg.Rest.Max)
	turn := num(float64(p.cfg.Weights.Turn))
	move := num(float64(p.cfg.Weights.Move))
	cats := make([]*ui.Signal[string], len(p.cfg.Categories))
	for i, c := range p.cfg.Categories {
		cats[i] = num(float64(c.Weight))
	}
	// 每種走路動畫各自的距離範圍
	moves := p.cfg.Moves.Actions
	distMin := make([]*ui.Signal[string], len(moves))
	distMax := make([]*ui.Signal[string], len(moves))
	for i, a := range moves {
		prm := a.params(p.cfg.Moves.Default)
		distMin[i], distMax[i] = num(prm.MinDist), num(prm.MaxDist)
	}
	errText := ui.NewSignal("")

	var win *mygo.Window
	save := func() {
		var bad []string
		parse := func(sig *ui.Signal[string], name string) float64 {
			v, err := strconv.ParseFloat(strings.TrimSpace(sig.Peek()), 64)
			if err != nil || v < 0 {
				bad = append(bad, name)
				return 0
			}
			return v
		}
		lo, hi := parse(restMin, "最短秒數"), parse(restMax, "最長秒數")
		t, m := parse(turn, "轉身"), parse(move, "走路")
		total := t + m
		ws := make([]float64, len(cats))
		for i, c := range p.cfg.Categories {
			ws[i] = parse(cats[i], c.ID)
			total += ws[i]
		}
		dists := make([][2]float64, len(moves))
		distBad := ""
		for i, a := range moves {
			dists[i] = [2]float64{parse(distMin[i], a.Clip+"最短"), parse(distMax[i], a.Clip+"最長")}
			if dists[i][0] > dists[i][1] || dists[i][1] == 0 {
				distBad = a.Clip
			}
		}
		switch {
		case len(bad) > 0:
			errText.Set("請填 0 以上的數字：" + strings.Join(bad, "、"))
		case lo > hi:
			errText.Set("最短秒數不能大於最長秒數")
		case distBad != "":
			errText.Set(distBad + "：最長距離要大於 0，且不能小於最短距離")
		case total == 0:
			errText.Set("比重至少要有一項大於 0")
		default:
			ids := make([]string, len(p.cfg.Categories))
			for i, c := range p.cfg.Categories {
				ids[i] = c.ID
			}
			p.cfg = loadConfig() // 以檔案為準，只改這幾項
			p.cfg.Rest = Rest{Min: lo, Max: hi}
			p.cfg.Weights = Weights{Turn: int(t), Move: int(m)}
			for i := range p.cfg.Categories {
				if j := slices.Index(ids, p.cfg.Categories[i].ID); j >= 0 {
					p.cfg.Categories[i].Weight = int(ws[j])
				}
			}
			for i := range p.cfg.Moves.Actions {
				a := &p.cfg.Moves.Actions[i]
				if j := slices.IndexFunc(moves, func(m MoveAction) bool { return m.Clip == a.Clip }); j >= 0 {
					a.MinDist, a.MaxDist = &dists[j][0], &dists[j][1]
				}
			}
			saveConfig(p.cfg)
			p.reload()
			win.Close()
		}
	}

	field := func(label string, v *ui.Signal[string], unit string) {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.Width(72))
			ui.TextInput(v).OnSubmit(save).Style(s.Width(80))
			ui.Text(unit)
		})
	}

	// 走路佔所有動作的比例，隨輸入即時更新
	movePct := func() string {
		val := func(sig *ui.Signal[string]) float64 {
			v, _ := strconv.ParseFloat(strings.TrimSpace(sig.Get()), 64)
			return max(v, 0)
		}
		m := val(move)
		total := val(turn) + m
		for _, c := range cats {
			total += val(c)
		}
		if total == 0 || m == 0 {
			return ""
		}
		// 一輪 = 發呆 + 動作（動畫大多 10 秒）
		round := (val(restMin)+val(restMax))/2 + 10
		return fmt.Sprintf("走路約佔 %.0f%% 的動作，平均約每 %.1f 分鐘走一次", m/total*100, round*total/m/60)
	}

	win = mygo.NewWindow(mygo.WindowOptions{
		Title:           "自主活動頻率",
		Width:           340,
		Height:          400 + 42*(len(cats)+len(moves)),
		BackgroundColor: "light-dark(#f5f5f7, #202020)",
		DisableResize:   true,
		DisableMaximize: true,
		DisableMinimize: true,
		AlwaysOnTop:     true, // 桌寵也置頂，不然會被它蓋住
		Content: ui.View(func() {
			ui.Column().Style(s.Padding(16), s.Gap(10)).Children(func() {
				ui.Text("每做完一個動作，先發呆一段時間（在最短與最長之間隨機）。").Style(s.FontSize(12))
				field("最短", restMin, "秒")
				field("最長", restMax, "秒")
				ui.Text("發呆完抽哪一類動作（相對比重，0 表示不做）：").Style(s.FontSize(12))
				field("轉身", turn, "")
				field("走路", move, "")
				for i, c := range p.cfg.Categories {
					field(c.ID, cats[i], "")
				}
				ui.Dynamic(func() {
					ui.Text(movePct()).Style(s.FontSize(12), s.TextColor(s.RGB(128, 128, 128)))
				})
				ui.Text("每次走路的距離（px，以寬 400 為準，會跟著大小縮放）：").Style(s.FontSize(12))
				for i, a := range moves {
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(a.Clip).Style(s.Width(96))
						ui.TextInput(distMin[i]).OnSubmit(save).Style(s.Width(64))
						ui.Text("~")
						ui.TextInput(distMax[i]).OnSubmit(save).Style(s.Width(64))
						ui.Text("px")
					})
				}
				ui.Dynamic(func() {
					if e := errText.Get(); e != "" {
						ui.Text(e).Style(s.FontSize(12), s.TextColor(s.RGB(220, 60, 60)))
					}
				})
				ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
					ui.Button("取消").OnClick(func() { win.Close() })
					ui.PrimaryButton("儲存").OnClick(save)
				})
			})
		}),
	})
	p.settings = win
	win.OnClosed(func() { p.settings = nil })
}
