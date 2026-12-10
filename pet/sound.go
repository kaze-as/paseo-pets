package main

import (
	_ "embed"
	"encoding/binary"
	"log"
	"math"
	"syscall"
	"time"
	"unsafe"
)

// 點擊音效取自 dsh-pet 的 click-duck.wav（16-bit PCM）。
//
//go:embed sounds/click.wav
var clickWav []byte

var (
	winmm     = syscall.NewLazyDLL("winmm.dll")
	playSound = winmm.NewProc("PlaySoundW")
)

const (
	sndAsync     = 0x0001
	sndNoDefault = 0x0002
	sndMemory    = 0x0004
	// 與 dsh-pet 相同：100ms 內只響一次，連點不會疊成噪音。
	clickThrottle = 100 * time.Millisecond
)

var (
	// 非同步播放時 Windows 直接讀這塊記憶體，所以要一直留著。
	scaledWav    []byte
	scaledVolume = -1.0
	lastClickAt  time.Time
)

// playClick 播點擊音效；音量 0 或關閉時不播。
func (p *pet) playClick() {
	vol := math.Max(0, math.Min(1, p.cfg.ClickVolume))
	if !p.cfg.ClickSound || vol == 0 || time.Since(lastClickAt) < clickThrottle {
		return
	}
	lastClickAt = time.Now()
	if vol != scaledVolume {
		scaledWav, scaledVolume = withVolume(clickWav, vol), vol
	}
	if ok, _, err := playSound.Call(uintptr(unsafe.Pointer(&scaledWav[0])), 0, sndAsync|sndNoDefault|sndMemory); ok == 0 {
		log.Printf("點擊音效播放失敗：%v", err)
	}
}

// withVolume 複製一份 WAV，把 16-bit PCM 樣本乘上音量（PlaySound 本身不能調音量）。
func withVolume(wav []byte, vol float64) []byte {
	out := append([]byte(nil), wav...)
	for i := 12; i+8 <= len(out); {
		size := int(binary.LittleEndian.Uint32(out[i+4:]))
		if string(out[i:i+4]) == "data" {
			data := out[i+8 : min(i+8+size, len(out))]
			for j := 0; j+1 < len(data); j += 2 {
				v := float64(int16(binary.LittleEndian.Uint16(data[j:]))) * vol
				binary.LittleEndian.PutUint16(data[j:], uint16(int16(v)))
			}
			break
		}
		i += 8 + size + size%2
	}
	return out
}
