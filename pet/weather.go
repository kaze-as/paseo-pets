package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// 天氣：用出口 IP 粗定位（ipwho.is），再向 Open-Meteo 查目前天氣；兩者都免 key。
const (
	weatherShow = 8 * time.Second
	weatherTTL  = 30 * time.Minute
	locateURL   = "https://ipwho.is/?lang=zh-CN&fields=success,city,latitude,longitude"
	forecastURL = "https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f" +
		"&current=temperature_2m,weather_code" +
		"&daily=temperature_2m_max,temperature_2m_min,precipitation_probability_max" +
		"&forecast_days=1&timezone=auto"
)

var (
	weatherMu   sync.Mutex
	weatherText string
	weatherCode int
	weatherAt   time.Time
	httpClient  = &http.Client{Timeout: 8 * time.Second}
)

// showWeather 是右鍵「查詢天氣」：先顯示查詢中，查到後換成天氣。
func (p *pet) showWeather() {
	p.noteSeq++
	seq := p.noteSeq
	p.note.Set(petNote{text: "查詢天氣中…"})
	p.popBubble(weatherShow)
	go func() {
		text, code, err := currentWeather()
		if err != nil {
			text = "查不到天氣，網路有通嗎？"
		}
		p.win.Update(func() {
			if seq != p.noteSeq {
				return
			}
			p.note.Set(petNote{text: text})
			d := weatherShow
			// 下雪就堆雪人（閒著時才播）。
			if err == nil && snowy(code) && p.idle() && p.grab == nil && p.flight == nil {
				p.reacting = false
				p.stopWalk()
				if p.reacting = p.start(clipSnow, false); p.reacting {
					d = max(d, p.clip.Peek().Duration())
				}
			}
			p.popBubble(d)
		})
	}()
}

// snowy：WMO 代碼是下雪類。
func snowy(code int) bool {
	switch code {
	case 71, 73, 75, 77, 85, 86:
		return true
	}
	return false
}

// currentWeather 回傳兩行天氣文字與 WMO 代碼；30 分鐘內重複查詢直接用上次的結果。
func currentWeather() (string, int, error) {
	weatherMu.Lock()
	defer weatherMu.Unlock()
	if weatherText != "" && time.Since(weatherAt) < weatherTTL {
		return weatherText, weatherCode, nil
	}
	var loc struct {
		Success   bool    `json:"success"`
		City      string  `json:"city"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}
	if err := getJSON(locateURL, &loc); err != nil {
		return "", 0, err
	}
	if !loc.Success {
		return "", 0, fmt.Errorf("IP 定位失敗")
	}
	var w struct {
		Current struct {
			Temp float64 `json:"temperature_2m"`
			Code int     `json:"weather_code"`
		} `json:"current"`
		Daily struct {
			Max  []float64 `json:"temperature_2m_max"`
			Min  []float64 `json:"temperature_2m_min"`
			Rain []float64 `json:"precipitation_probability_max"`
		} `json:"daily"`
	}
	if err := getJSON(fmt.Sprintf(forecastURL, loc.Latitude, loc.Longitude), &w); err != nil {
		return "", 0, err
	}
	text := fmt.Sprintf("%s %s %.0f°C", loc.City, wmoText(w.Current.Code), w.Current.Temp)
	if d := w.Daily; len(d.Max) > 0 && len(d.Min) > 0 && len(d.Rain) > 0 {
		text += fmt.Sprintf("\n今天 %.0f~%.0f°C 降雨 %.0f%%", d.Min[0], d.Max[0], d.Rain[0])
	}
	weatherText, weatherCode, weatherAt = text, w.Current.Code, time.Now()
	return text, weatherCode, nil
}

func getJSON(url string, v any) error {
	res, err := httpClient.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(v)
}

// wmoText 把 WMO 天氣代碼換成短短的中文。
func wmoText(code int) string {
	switch code {
	case 0:
		return "晴"
	case 1:
		return "大致晴"
	case 2:
		return "多雲"
	case 3:
		return "陰"
	case 45, 48:
		return "霧"
	case 51, 53, 55:
		return "毛毛雨"
	case 56, 57, 66, 67:
		return "凍雨"
	case 61:
		return "小雨"
	case 63:
		return "中雨"
	case 65:
		return "大雨"
	case 71, 77:
		return "小雪"
	case 73:
		return "中雪"
	case 75:
		return "大雪"
	case 80, 81, 82:
		return "陣雨"
	case 85, 86:
		return "陣雪"
	case 95:
		return "雷雨"
	case 96, 99:
		return "雷雨冰雹"
	}
	return "天氣不明"
}
