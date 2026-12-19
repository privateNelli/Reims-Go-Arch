package ocr

import (
	"image"
	"testing"
)

func TestParseRapidOCRResultLogSubtractsPadding(t *testing.T) {
	log := "" +
		"=====Start detect=====\n" +
		"TextBox[0](+padding)[score(0.714319),[x: 86, y: 108], [x: 185, y: 108], [x: 185, y: 126], [x: 86, y: 126]]\n" +
		"textLine[0](Install macOS Tahoe)\n" +
		"=====End detect=====\n"
	got, err := parseRapidOCRResultLog(log, 50, image.Rect(0, 0, 640, 180))
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "Install macOS Tahoe" {
		t.Fatalf("text = %q", got.Text)
	}
	if len(got.Lines) != 1 {
		t.Fatalf("lines = %d", len(got.Lines))
	}
	want := image.Rect(36, 58, 135, 76)
	if got.Lines[0].Rect != want {
		t.Fatalf("rect = %v, want %v", got.Lines[0].Rect, want)
	}
}

func TestRapidOCRMaxSideLenKeepsLargeGuestFramesReadable(t *testing.T) {
	if got := rapidOCRMaxSideLen(image.Rect(0, 0, 640, 180)); got != 1024 {
		t.Fatalf("small frame max side = %d, want 1024", got)
	}
	if got := rapidOCRMaxSideLen(image.Rect(0, 0, 3812, 1972)); got != 2560 {
		t.Fatalf("4K frame max side = %d, want 2560", got)
	}
	if got := rapidOCRMaxSideLen(image.Rect(0, 0, 1600, 900)); got != 1600 {
		t.Fatalf("1600px frame max side = %d, want 1600", got)
	}
}
