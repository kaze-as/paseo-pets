package main

import (
	"encoding/json"
	"net"
	"net/http"
)

// serve 在本機監聽，收到 POST /state {"state":"working"} 就交給 onState。
// usage 有帶才更新額度，沒帶傳 nil。
func serve(addr string, onState func(State, *[]Usage)) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /state", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			State State    `json:"state"`
			Usage *[]Usage `json:"usage"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil || !body.State.valid() {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}
		onState(body.State, body.Usage)
		w.WriteHeader(http.StatusNoContent)
	})
	go http.Serve(ln, mux)
	return nil
}
