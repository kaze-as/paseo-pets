package main

import "testing"

func TestPickLineAvoidsRepeat(t *testing.T) {
	lines := []string{"a", "b", "c"}
	for range 200 {
		if l := pickLine(lines, "b"); l == "b" {
			t.Fatal("連續抽到同一句")
		}
	}
	if pickLine(nil, "") != "" || pickLine([]string{"x"}, "x") != "x" {
		t.Fatal("空清單或只有一句時結果不對")
	}
}

func TestDefaultStateLines(t *testing.T) {
	cfg := defaultConfig()
	if !cfg.Chat.SpeakStates {
		t.Fatal("預設應念出工作狀態台詞")
	}
	for _, st := range []State{Working, Waiting, Done, Failed} {
		if len(cfg.StateLines[st]) == 0 {
			t.Fatalf("%s 沒有預設台詞", st)
		}
	}
	if len(cfg.StateLines[Idle]) != 0 {
		t.Fatal("idle 不該說話")
	}
}
