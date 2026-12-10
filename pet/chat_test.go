package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReplyStickers(t *testing.T) {
	const reply = "給你看！[圖:../outside.png][圖: a.png][圖：a.png][圖:b.gif][圖:c.jpg]"
	allowed := []string{"a.png", "b.gif", "c.jpg"}
	for _, tt := range []struct {
		name    string
		allowed []string
		limit   int
		want    []string
	}{
		{"disabled", nil, 2, nil},
		{"single", allowed, 1, []string{"a.png"}},
		{"multiple", allowed, 2, []string{"a.png", "b.gif"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			text, images := replyStickers(reply, tt.allowed, tt.limit)
			if text != "給你看！" || !slices.Equal(images, tt.want) {
				t.Fatalf("got %q and %v, want clean text and %v", text, images, tt.want)
			}
		})
	}
}

func TestLoadChatStickers(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	path := chatPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	const history = `[{"text":"legacy","image":"old.png"},{"text":"new","images":["a.png","b.gif"]}]`
	if err := os.WriteFile(path, []byte(history), 0o644); err != nil {
		t.Fatal(err)
	}
	messages := loadChat()
	if len(messages) != 2 || !slices.Equal(messages[0].Images, []string{"old.png"}) ||
		!slices.Equal(messages[1].Images, []string{"a.png", "b.gif"}) {
		t.Fatalf("unexpected chat history: %+v", messages)
	}
}
