package main

import (
	"bytes"
	"errors"
	"image"
	"io"
	"testing"
)

func TestTrimmedDragLoop(t *testing.T) {
	data, err := clipFS.ReadFile("clips/" + clipDrag + ".webp")
	if err != nil {
		t.Fatal(err)
	}
	dec, err := newWebPDecoder(data)
	if err != nil {
		t.Fatal(err)
	}
	clip := dec.(*webpAnim)
	clip.trim(22, 96)
	var first []byte
	for range 2 {
		var frames int
		for {
			frame, err := clip.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if frames == 0 {
				pix := frame.Image.(*image.RGBA).Pix
				if first == nil {
					first = bytes.Clone(pix)
				} else if !bytes.Equal(first, pix) {
					t.Fatal("first frame changed after rewind")
				}
			}
			frames++
		}
		if frames != 74 {
			t.Fatalf("decoded %d frames, want 74", frames)
		}
		if err := clip.Rewind(); err != nil {
			t.Fatal(err)
		}
	}
}
