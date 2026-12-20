package ocr

import (
	"image"
	"strings"
)

func splitLineWords(text string, rect image.Rectangle) []Word {
	fields := strings.Fields(text)
	if len(fields) <= 1 || rect.Empty() {
		return []Word{{Text: text, Rect: rect}}
	}
	totalRunes := 0
	for _, f := range fields {
		totalRunes += len([]rune(f))
	}
	if totalRunes <= 0 {
		return []Word{{Text: text, Rect: rect}}
	}
	width := rect.Dx()
	out := make([]Word, 0, len(fields))
	cursor := 0
	for i, f := range fields {
		rLen := len([]rune(f))
		x0 := rect.Min.X + cursor*width/totalRunes
		cursor += rLen
		x1 := rect.Min.X + cursor*width/totalRunes
		if i == len(fields)-1 || x1 <= x0 {
			if i == len(fields)-1 {
				x1 = rect.Max.X
			} else {
				x1 = x0 + 1
			}
		}
		out = append(out, Word{
			Text: f,
			Rect: image.Rect(x0, rect.Min.Y, x1, rect.Max.Y),
		})
	}
	return out
}
