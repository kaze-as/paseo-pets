package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const replyBubbleWidth = 240

type petNote struct {
	text   string
	images []string
	speech bool
}

func (p *pet) refreshReply() {
	if !p.bubble.Peek() || !p.note.Peek().speech {
		if p.reply != nil && p.reply.IsVisible() {
			p.reply.Hide()
		}
		return
	}

	pet := p.win.Bounds()
	area := workAreaFor(pet)
	x := pet.X + p.lay.char.X + p.lay.char.Width/2 - replyBubbleWidth/2
	x = max(area.X, min(x, area.X+area.Width-replyBubbleWidth))
	head := pet.Y + p.lay.char.Y
	feet := head + p.lay.char.Height
	y := head - replyBubbleHeight
	below := y < area.Y && area.Y+area.Height-feet > head-area.Y
	if below {
		y = feet
	}
	y = max(area.Y, min(y, area.Y+area.Height-replyBubbleHeight))
	p.replyBelow.Set(below)
	bounds := mygo.Rectangle{X: x, Y: y, Width: replyBubbleWidth, Height: replyBubbleHeight}

	if p.reply == nil {
		p.reply = mygo.NewWindow(mygo.WindowOptions{
			Title: "Pets 對話泡泡", Parent: p.win,
			Width: bounds.Width, Height: bounds.Height, Position: &mygo.Point{X: x, Y: y},
			Hidden: true, Frameless: true, Transparent: true, AlwaysOnTop: p.cfg.AlwaysOnTop,
			SkipTaskbar: true, DisableShadow: true, DisableResize: true,
			DisableFocus: true, IgnoreMouseEvents: true,
			Content: ui.View(func() {
				ui.Current().Root().Style(s.Background(s.Transparent))
				ui.Dynamic(func() {
					note := p.note.Get()
					if note.speech {
						below := p.replyBelow.Get()
						align := s.End
						if below {
							align = s.Start
						}
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(align)).Children(func() {
							replyBubbleView(note.text, note.images, replyBubbleWidth, below)
						})
					}
				})
			}),
		})
	} else if p.reply.Bounds() != bounds {
		p.reply.SetBounds(bounds)
	}
	if !hidden && !p.reply.IsVisible() {
		p.reply.ShowInactive()
	}
}
