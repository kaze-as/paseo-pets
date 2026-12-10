package main

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// replyBubbleHeight 是卡片連同尖角的總高度上限（DIP）。
const replyBubbleHeight = 300

const (
	replyBubbleMinWidth  = 200
	replyBubblePadding   = 12
	replyBubbleTailWidth = 28
	replyBubbleTailSize  = 14
	replyBubbleGridGap   = 6
)

var (
	replyBubbleBackground = s.RGB(255, 253, 248)
	replyBubbleForeground = s.RGB(58, 49, 45)
	replyBubbleBorder     = s.RGB(232, 223, 214)
	replyBubbleImageBack  = s.RGB(246, 241, 235)
	replyBubbleTail       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 28 14"><path d="M0 0h28L15.4 12.4a2 2 0 0 1-2.8 0Z"/></svg>`))
)

// replyBubbleView 畫出桌寵的圖文回覆卡片；below 為真時，尖角朝上並放在卡片上方。
func replyBubbleView(text string, images []string, width int, below bool) {
	width = max(width, replyBubbleMinWidth)
	text = strings.TrimSpace(text)

	type replyImage struct {
		name   string
		bitmap *ui.Bitmap
	}
	available := make([]replyImage, 0, min(len(images), 6))
	for _, name := range images {
		if bitmap := stickerBitmap(name); bitmap != nil {
			available = append(available, replyImage{name: name, bitmap: bitmap})
			if len(available) == 6 {
				break
			}
		}
	}

	textLines := 6
	if len(available) == 1 {
		textLines = 3
	} else if len(available) > 1 {
		textLines = 2
	}

	tail := func() {
		attrs := []s.Attr{
			s.Width(replyBubbleTailWidth),
			s.Height(replyBubbleTailSize),
			s.TextColor(replyBubbleBackground),
			s.AlignSelf(s.Center),
			s.NoShrink(true),
		}
		if below {
			attrs = append(attrs, s.Rotate(180), s.MarginBottom(-1))
		} else {
			attrs = append(attrs, s.MarginTop(-1))
		}
		ui.Icon(replyBubbleTail).Style(attrs...)
	}

	ui.Column().Style(s.Width(width), s.MaxHeight(replyBubbleHeight)).Children(func() {
		if below {
			tail()
		}
		ui.Column().Style(
			s.Width(s.Fill),
			s.MaxHeight(replyBubbleHeight-replyBubbleTailSize),
			s.Padding(replyBubblePadding),
			s.Gap(10),
			s.Background(replyBubbleBackground),
			s.BorderWidth(1),
			s.BorderStyle(s.Solid),
			s.BorderColor(replyBubbleBorder),
			s.Radius(18),
			s.Shadow(s.BoxShadow{Y: 5, Blur: 14, Color: s.RGBA(66, 48, 35, 0.16)}),
			s.Overflow(s.Clip),
		).Children(func() {
			switch len(available) {
			case 0:
			case 1:
				image := available[0]
				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(136),
					s.Background(replyBubbleImageBack),
					s.Radius(12),
					s.Overflow(s.Clip),
				).Children(func() {
					ui.Image(image.bitmap).Fit(ui.Contain).Label(image.name).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			default:
				innerWidth := width - 2*(replyBubblePadding+1)
				cellWidth := float32(innerWidth-replyBubbleGridGap) / 2
				ui.Column().Style(s.Gap(replyBubbleGridGap), s.AlignSelf(s.Center)).Children(func() {
					for first := 0; first < len(available); first += 2 {
						last := min(first+2, len(available))
						ui.Row().Style(s.Gap(replyBubbleGridGap), s.Justify(s.Center)).Children(func() {
							for _, image := range available[first:last] {
								ui.Box().Style(
									s.Width(cellWidth),
									s.Height(64),
									s.Background(replyBubbleImageBack),
									s.Radius(10),
									s.Overflow(s.Clip),
								).Children(func() {
									ui.Image(image.bitmap).Fit(ui.Contain).Label(image.name).Style(s.Width(s.Fill), s.Height(s.Fill))
								})
							}
						})
					}
				})
			}
			if text != "" {
				ui.Text(text).Style(
					s.FontSize(15),
					s.FontWeight(s.Semibold),
					s.LineHeight(1.35),
					s.TextColor(replyBubbleForeground),
					s.TextAlign(s.Center),
					s.BreakAll(true),
					s.MaxLines(textLines),
					s.Ellipsis("…"),
				)
			}
		})
		if !below {
			tail()
		}
	})
}
