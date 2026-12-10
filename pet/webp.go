package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/draw"
	"io"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/webp"
)

// webpAnim 解動畫 WebP（ANIM/ANMF）。x/image/webp 只會解單張，
// 所以每個 ANMF 包回一張獨立的 WebP 給它解，再自己疊到畫布上。
type webpAnim struct {
	frames   []webpFrame
	pic      *image.RGBA
	next     int
	first    int
	firstPix []byte
}

type webpFrame struct {
	data         []byte // 單張 WebP
	rect         image.Rectangle
	delay        time.Duration
	blend        bool // 疊在前一張上；否則直接取代這個範圍
	disposeClear bool // 顯示完把範圍清成透明
}

func le24(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 }

// newClipDecoder 依檔頭選解碼器：PNG（APNG）、GIF 或 WebP。
func newClipDecoder(data []byte) (ui.VideoDecoder, error) {
	switch {
	case bytes.HasPrefix(data, []byte("GIF8")):
		return ui.NewGIFDecoder(data)
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return newWebPDecoder(data)
	}
	return ui.NewAPNGDecoder(data)
}

func newWebPDecoder(data []byte) (ui.VideoDecoder, error) {
	var (
		frames []webpFrame
		w, h   int
	)
	rest := data[12:]
	for len(rest) >= 8 {
		kind, n := string(rest[:4]), int(binary.LittleEndian.Uint32(rest[4:8]))
		if 8+n > len(rest) {
			return nil, errors.New("webp: 檔案不完整")
		}
		body := rest[8 : 8+n]
		rest = rest[min(8+n+n&1, len(rest)):]
		switch kind {
		case "VP8X":
			w, h = le24(body[4:])+1, le24(body[7:])+1
		case "ANMF":
			x, y := le24(body)*2, le24(body[3:])*2
			fw, fh := le24(body[6:])+1, le24(body[9:])+1
			delay := time.Duration(le24(body[12:])) * time.Millisecond
			if delay <= 10*time.Millisecond {
				delay = 100 * time.Millisecond
			}
			frames = append(frames, webpFrame{
				data:         wrapWebP(body[16:], fw, fh),
				rect:         image.Rect(x, y, x+fw, y+fh),
				delay:        delay,
				blend:        body[15]&2 == 0,
				disposeClear: body[15]&1 != 0,
			})
		}
	}
	if len(frames) == 0 {
		img, err := webp.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		b := img.Bounds()
		w, h = b.Dx(), b.Dy()
		frames = []webpFrame{{data: data, rect: image.Rect(0, 0, w, h), delay: 100 * time.Millisecond}}
	}
	return &webpAnim{frames: frames, pic: image.NewRGBA(image.Rect(0, 0, w, h))}, nil
}

// wrapWebP 把 ANMF 裡的 ALPH/VP8/VP8L 子區塊包成一張獨立的 WebP。
func wrapWebP(chunks []byte, w, h int) []byte {
	var b bytes.Buffer
	b.WriteString("RIFF\x00\x00\x00\x00WEBP")
	if bytes.HasPrefix(chunks, []byte("ALPH")) {
		b.WriteString("VP8X")
		b.Write([]byte{10, 0, 0, 0, 0x10, 0, 0, 0})
		b.Write([]byte{byte(w - 1), byte((w - 1) >> 8), byte((w - 1) >> 16)})
		b.Write([]byte{byte(h - 1), byte((h - 1) >> 8), byte((h - 1) >> 16)})
	}
	b.Write(chunks)
	out := b.Bytes()
	binary.LittleEndian.PutUint32(out[4:], uint32(len(out)-8))
	return out
}

func (d *webpAnim) Next() (ui.VideoFrame, error) {
	i := d.next
	if i >= len(d.frames) {
		return ui.VideoFrame{}, io.EOF
	}
	f := &d.frames[i]
	img, err := webp.Decode(bytes.NewReader(f.data))
	if err != nil {
		return ui.VideoFrame{}, err
	}
	if i > 0 && d.frames[i-1].disposeClear {
		draw.Draw(d.pic, d.frames[i-1].rect, image.Transparent, image.Point{}, draw.Src)
	}
	r := f.rect.Intersect(d.pic.Bounds())
	if src, ok := img.(*image.NYCbCrA); ok {
		blendNYCbCrA(d.pic, r, src, f.blend)
	} else {
		op := draw.Src
		if f.blend {
			op = draw.Over
		}
		draw.Draw(d.pic, r, img, img.Bounds().Min, op)
	}
	d.next++
	return ui.VideoFrame{Image: d.pic, Duration: f.delay}, nil
}

// blendNYCbCrA 是 draw.Draw 的快速版：通用路徑每個像素都走介面，太慢。
func blendNYCbCrA(dst *image.RGBA, r image.Rectangle, src *image.NYCbCrA, over bool) {
	sb := src.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		sy := sb.Min.Y + y - r.Min.Y
		di := dst.PixOffset(r.Min.X, y)
		for x := r.Min.X; x < r.Max.X; x++ {
			sx := sb.Min.X + x - r.Min.X
			a := uint32(src.A[src.AOffset(sx, sy)])
			p := dst.Pix[di : di+4 : di+4]
			di += 4
			if a == 0 {
				if !over {
					p[0], p[1], p[2], p[3] = 0, 0, 0, 0
				}
				continue
			}
			yi, ci := src.YOffset(sx, sy), src.COffset(sx, sy)
			cr, cg, cb := vp8ToRGB(src.Y[yi], src.Cb[ci], src.Cr[ci])
			// 預乘 alpha
			pr, pg, pb := uint32(cr)*a/255, uint32(cg)*a/255, uint32(cb)*a/255
			if over && a < 255 {
				k := 255 - a
				pr += uint32(p[0]) * k / 255
				pg += uint32(p[1]) * k / 255
				pb += uint32(p[2]) * k / 255
				a += uint32(p[3]) * k / 255
			}
			p[0], p[1], p[2], p[3] = byte(pr), byte(pg), byte(pb), byte(a)
		}
	}
}

// vp8ToRGB 依 libwebp 的換算（BT.601、Y 16~235）轉 RGB。
// x/image/webp 把 VP8 的 YUV 標成 JPEG 的全範圍 YCbCr，照它轉會偏灰、對比變淡。
func vp8ToRGB(y, cb, cr uint8) (uint8, uint8, uint8) {
	yy := 19077 * (int32(y) - 16) // 1.164 * 2^14
	u, v := int32(cb)-128, int32(cr)-128
	r := (yy + 26149*v + 1<<13) >> 14
	g := (yy - 6419*u - 13320*v + 1<<13) >> 14
	b := (yy + 33050*u + 1<<13) >> 14
	return clamp8(r), clamp8(g), clamp8(b)
}

func clamp8(v int32) uint8 {
	return uint8(min(max(v, 0), 255))
}

func (d *webpAnim) Rewind() error {
	d.next = d.first
	clear(d.pic.Pix)
	copy(d.pic.Pix, d.firstPix)
	return nil
}

// trim 保留 [first, end) 的影格，並保存疊圖所需的起始畫布。
func (d *webpAnim) trim(first, end int) {
	for range first {
		d.Next()
	}
	d.frames = d.frames[:end]
	d.first = first
	d.firstPix = bytes.Clone(d.pic.Pix)
}

func (d *webpAnim) Duration() time.Duration {
	var t time.Duration
	for _, f := range d.frames[d.first:] {
		t += f.delay
	}
	return t
}
