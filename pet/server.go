package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// serve 在本機監聽，收到 POST /state {"state":"working"} 就交給 onState。
// usage 有帶才更新額度，沒帶傳 nil。
func serve(addr string, onState func(State, *[]Usage, map[string]State)) {
	http.HandleFunc("POST /state", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			State  State            `json:"state"`
			Usage  *[]Usage         `json:"usage"`
			Agents map[string]State `json:"agents"` // 各 agent 的狀態；nil 表示舊版插件
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		onState(body.State, body.Usage, body.Agents)
		w.WriteHeader(http.StatusNoContent)
	})
	go func() { log.Printf("狀態伺服器停止（%s）：%v", addr, http.ListenAndServe(addr, nil)) }()
}
