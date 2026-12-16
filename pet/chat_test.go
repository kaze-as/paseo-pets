package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReplyStickers(t *testing.T) {
	const reply = "給你看！[圖:../outside.png][圖: a.png][圖：a.png][圖:b.gif][圖:c.jpg]"
	allowed := stickerSet{files: []string{"a.png", "b.gif", "c.jpg"}}
	for _, tt := range []struct {
		name    string
		allowed stickerSet
		limit   int
		want    []string
	}{
		{"disabled", stickerSet{}, 2, nil},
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

func TestListStickersRecursive(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	root := stickerDir()
	for _, f := range []string{"a.png", "開心/比讚.PNG", "開心/深/哭.gif", "notes.txt", ".hidden/x.png"} {
		p := filepath.Join(root, filepath.FromSlash(f))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, nil, 0o644)
	}
	set := listStickers()
	if !slices.Equal(set.files, []string{"a.png"}) || len(set.cats) != 1 ||
		!slices.Equal(set.cats["開心"], []string{"開心/比讚.PNG", "開心/深/哭.gif"}) {
		t.Fatalf("unexpected sticker set: %+v", set)
	}
	if p := set.prompt(2); !strings.Contains(p, "開心") || !strings.Contains(p, "a.png") || strings.Contains(p, "比讚") {
		t.Fatalf("prompt should list categories and root files only: %q", p)
	}

	// 分類名稱抽裡面的圖、同一則不重複；用完就不再給；完整路徑也接受。
	_, images := replyStickers("[圖:開心][圖:開心][圖:開心][圖:a.png][圖:開心/比讚.PNG][圖:難過]", set, 6)
	if len(images) != 3 || images[2] != "a.png" || images[0] == images[1] ||
		!slices.Contains(set.cats["開心"], images[0]) || !slices.Contains(set.cats["開心"], images[1]) {
		t.Fatalf("unexpected images: %v", images)
	}
	if _, images := replyStickers("[圖:開心/比讚.PNG]", set, 6); !slices.Equal(images, []string{"開心/比讚.PNG"}) {
		t.Fatalf("full path should resolve: %v", images)
	}

	// 分類和根目錄圖檔加起來超過上限時，提示只列 maxStickers 個。
	for i := range maxStickers + 20 {
		p := filepath.Join(root, fmt.Sprintf("cat%03d", i), "x.png")
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, nil, 0o644)
	}
	if n := strings.Count(listStickers().prompt(1), "cat"); n > maxStickers {
		t.Fatalf("prompt lists %d categories, want at most %d", n, maxStickers)
	}
	for _, bad := range []string{"../x.png", "/x.png", `a\b.png`, "C:x.png", "a].png", ""} {
		if validStickerName(bad) {
			t.Fatalf("%q should be rejected", bad)
		}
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
