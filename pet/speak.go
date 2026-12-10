package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/net/websocket"
)

// 朗讀跟 dsh-pet 一樣用微軟 Edge「大聲朗讀」的線上神經語音：合成 mp3 後用 Windows 的 MCI 播放。
// 協定照 @andresaya/edge-tts 1.9.1；服務改版時通常只要更新這幾個常數。
const (
	edgeURL      = "wss://api.msedgeservices.com/tts/cognitiveservices/websocket/v1"
	edgeToken    = "6A5AA1D4EAFF4E9FB37E23D68491D6F4"
	edgeGECVer   = "1-155.0.4283.45"
	edgeUA       = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/155.0.0.0 Safari/537.36 Edg/155.0.0.0"
	edgeOrigin   = "chrome-extension://jdiccldimpdaibmpdkjnbmckianbfold"
	edgeTimeout  = 20 * time.Second
	defaultVoice = "zh-CN-XiaoyiNeural"
)

// voices 是設定視窗可選的音色（前四個是 dsh-pet 內建的）；config.json 的 chat.voice 也可填其他 Edge 音色名稱。
var voices = []struct{ id, label string }{
	{"zh-CN-XiaoyiNeural", "曉伊（女・活潑）"},
	{"zh-CN-XiaoxiaoNeural", "曉曉（女・通用）"},
	{"zh-CN-YunxiNeural", "雲希（男・年輕）"},
	{"zh-CN-YunjianNeural", "雲健（男・沉穩）"},
	{"zh-TW-HsiaoChenNeural", "曉臻（女・台灣）"},
	{"zh-TW-HsiaoYuNeural", "曉雨（女・台灣）"},
	{"zh-TW-YunJheNeural", "雲哲（男・台灣）"},
}

type speech struct {
	text, voice string
	volume      int                   // 0~1000（MCI）
	onPlay      func(d time.Duration) // 開始出聲時呼叫，d 是這句的長度
}

// 只留最新的一句：新的一句進來，還沒念的那句就丟掉，正在念的也會停下。
var speechQueue = make(chan speech, 1)

func init() { go speechLoop() }

// speak 排一句話來念；onPlay 可為 nil。
func speak(text, voice string, volume float64, onPlay func(time.Duration)) {
	vol := int(math.Round(math.Max(0, math.Min(1, volume)) * 1000))
	text = strings.TrimSpace(stickerTag.ReplaceAllString(text, ""))
	if vol == 0 || text == "" {
		return
	}
	if voice == "" {
		voice = defaultVoice
	}
	select {
	case <-speechQueue:
	default:
	}
	select {
	case speechQueue <- speech{text, voice, vol, onPlay}:
	default:
	}
}

// speechLoop 在固定的執行緒上合成並播放（MCI 的裝置屬於開啟它的執行緒）。
func speechLoop() {
	runtime.LockOSThread()
	file := filepath.Join(os.TempDir(), "pets-voice.mp3")
	for sp := range speechQueue {
		audio, err := edgeTTS(sp.text, sp.voice)
		if err != nil {
			log.Printf("語音合成失敗：%v", err)
			continue
		}
		if len(speechQueue) > 0 { // 合成期間又來了新的一句
			continue
		}
		if err := os.WriteFile(file, audio, 0o644); err != nil {
			log.Printf("語音存檔失敗：%v", err)
			continue
		}
		play(file, sp)
	}
}

// play 播放 mp3，播完或有新的一句時停止。
func play(file string, sp speech) {
	mci("close pets_voice")
	if _, err := mci(fmt.Sprintf(`open "%s" type mpegvideo alias pets_voice`, file)); err != nil {
		log.Printf("語音播放失敗：%v", err)
		return
	}
	defer mci("close pets_voice")
	mci(fmt.Sprintf("setaudio pets_voice volume to %d", sp.volume))
	if _, err := mci("play pets_voice"); err != nil {
		log.Printf("語音播放失敗：%v", err)
		return
	}
	if sp.onPlay != nil {
		var ms int
		if s, err := mci("status pets_voice length"); err == nil {
			fmt.Sscan(s, &ms)
		}
		sp.onPlay(time.Duration(ms) * time.Millisecond)
	}
	for len(speechQueue) == 0 {
		time.Sleep(100 * time.Millisecond)
		if mode, err := mci("status pets_voice mode"); err != nil || mode != "playing" {
			return
		}
	}
}

var mciSendString = winmm.NewProc("mciSendStringW")

// mci 送一個 MCI 命令，回傳它的文字結果。
func mci(cmd string) (string, error) {
	c, _ := syscall.UTF16PtrFromString(cmd)
	buf := make([]uint16, 128)
	r, _, _ := mciSendString.Call(uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	if r != 0 {
		return "", fmt.Errorf("MCI 錯誤 %d（%s）", r, cmd)
	}
	return syscall.UTF16ToString(buf), nil
}

// edgeTTS 把一段文字合成 mp3。
func edgeTTS(text, voice string) ([]byte, error) {
	cfg, err := websocket.NewConfig(fmt.Sprintf("%s?Ocp-Apim-Subscription-Key=%s&Sec-MS-GEC=%s&Sec-MS-GEC-Version=%s&ConnectionId=%s",
		edgeURL, edgeToken, secMsGec(), edgeGECVer, randomHex()), edgeOrigin)
	if err != nil {
		return nil, err
	}
	cfg.Header.Set("User-Agent", edgeUA)
	cfg.Header.Set("Pragma", "no-cache")
	cfg.Header.Set("Cache-Control", "no-cache")
	cfg.Header.Set("Cookie", "MUID="+strings.ToUpper(randomHex()))
	ws, err := websocket.DialConfig(cfg)
	if err != nil {
		return nil, err
	}
	defer ws.Close()
	ws.SetDeadline(time.Now().Add(edgeTimeout))

	ts := time.Now().UTC().Format("Mon Jan 02 2006 15:04:05 GMT+0000 (Coordinated Universal Time)")
	config := "X-Timestamp:" + ts + "\r\nContent-Type:application/json; charset=utf-8\r\nPath:speech.config\r\n\r\n" +
		`{"context":{"synthesis":{"audio":{"metadataoptions":{"sentenceBoundaryEnabled":false,"wordBoundaryEnabled":false},"outputFormat":"audio-24khz-48kbitrate-mono-mp3"}}}}`
	ssml := fmt.Sprintf(`<speak version="1.0" xmlns="http://www.w3.org/2001/10/synthesis" xml:lang="en-US"><voice name="%s"><prosody pitch="+0Hz" rate="+0%%" volume="+0%%">%s</prosody></voice></speak>`,
		voice, xmlEscape(text))
	req := "X-RequestId:" + randomHex() + "\r\nContent-Type:application/ssml+xml\r\nX-Timestamp:" + ts + "\r\nPath:ssml\r\n\r\n" + ssml
	if err := websocket.Message.Send(ws, config); err != nil {
		return nil, err
	}
	if err := websocket.Message.Send(ws, req); err != nil {
		return nil, err
	}

	var audio []byte
	for {
		var f wsFrame
		if err := frameCodec.Receive(ws, &f); err != nil {
			if len(audio) > 0 {
				return audio, nil
			}
			return nil, fmt.Errorf("Edge 語音沒有回應（%v）", err)
		}
		if !f.binary {
			if strings.Contains(string(f.data), "Path:turn.end") {
				break
			}
			continue
		}
		if len(f.data) < 2 {
			continue
		}
		n := int(f.data[0])<<8 | int(f.data[1])
		if 2+n <= len(f.data) && strings.Contains(string(f.data[2:2+n]), "Path:audio") {
			audio = append(audio, f.data[2+n:]...)
		}
	}
	if len(audio) == 0 {
		return nil, errors.New("Edge 語音沒有回傳聲音（音色名稱可能不對）")
	}
	return audio, nil
}

type wsFrame struct {
	data   []byte
	binary bool
}

// frameCodec 收一個 WebSocket 訊息並記下它是文字還是二進位。
var frameCodec = websocket.Codec{
	Marshal: func(v any) ([]byte, byte, error) { return nil, 0, errors.New("unused") },
	Unmarshal: func(data []byte, payloadType byte, v any) error {
		f := v.(*wsFrame)
		f.data, f.binary = data, payloadType == websocket.BinaryFrame
		return nil
	},
}

// secMsGec 是 Edge 要求的時效簽章：以 5 分鐘為單位的 Windows 時間刻度加上 token 做 SHA-256。
func secMsGec() string {
	ticks := time.Now().Unix() + 11644473600
	ticks -= ticks % 300
	sum := sha256.Sum256(fmt.Appendf(nil, "%d%s", ticks*10_000_000, edgeToken))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func randomHex() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;").Replace(s)
}
