package main

import (
	"encoding/base64"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"sync"
	"unicode/utf16"
)

// speakScript 用 Windows 內建的 System.Speech 念 PETS_TEXT。
// 沒指定語音就挑第一個繁中語音，其次任何中文語音，再不然用系統預設。
const speakScript = `
Add-Type -AssemblyName System.Speech
$s = New-Object System.Speech.Synthesis.SpeechSynthesizer
$names = $s.GetInstalledVoices() | Where-Object { $_.Enabled } | ForEach-Object { $_.VoiceInfo }
$v = $env:PETS_VOICE
if (-not $v) { $v = ($names | Where-Object { $_.Culture.Name -eq 'zh-TW' } | Select-Object -First 1).Name }
if (-not $v) { $v = ($names | Where-Object { $_.Culture.Name -like 'zh*' } | Select-Object -First 1).Name }
if ($v) { try { $s.SelectVoice($v) } catch {} }
$s.Volume = [int]$env:PETS_VOLUME
$s.Speak($env:PETS_TEXT)
`

var (
	speakMu  sync.Mutex
	speaking *exec.Cmd
)

// speak 在背景念一句話；前一句還沒念完就先停掉。
func speak(text, voice string, volume float64) {
	vol := int(math.Round(math.Max(0, math.Min(1, volume)) * 100))
	if vol == 0 || text == "" {
		return
	}
	speakMu.Lock()
	defer speakMu.Unlock()
	if speaking != nil && speaking.Process != nil {
		_ = speaking.Process.Kill()
	}
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodePS(speakScript))
	// 用環境變數傳文字：Windows 的環境變數是 Unicode，不必管主控台編碼。
	cmd.Env = append(os.Environ(), "PETS_TEXT="+text, "PETS_VOICE="+voice, fmt.Sprintf("PETS_VOLUME=%d", vol))
	cmd.SysProcAttr = hiddenProc()
	if err := cmd.Start(); err != nil {
		log.Printf("語音無法啟動：%v", err)
		speaking = nil
		return
	}
	speaking = cmd
	go func() {
		_ = cmd.Wait()
		speakMu.Lock()
		if speaking == cmd {
			speaking = nil
		}
		speakMu.Unlock()
	}()
}

// encodePS 把腳本轉成 -EncodedCommand 要的 UTF-16LE base64。
func encodePS(script string) string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, c := range u {
		b[2*i], b[2*i+1] = byte(c), byte(c>>8)
	}
	return base64.StdEncoding.EncodeToString(b)
}
