package main

import (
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
		switch {
		case len(bad) > 0:
			errText.Set("請填 0 以上的數字：" + strings.Join(bad, "、"))
		case lo > hi:
			errText.Set("最短秒數不能大於最長秒數")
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

	win = mygo.NewWindow(mygo.WindowOptions{
		Title:           "自主活動頻率",
		Width:           300,
		Height:          330 + 42*len(cats),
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
