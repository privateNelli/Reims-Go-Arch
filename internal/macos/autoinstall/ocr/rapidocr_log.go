package ocr

import (
	"fmt"
	"image"
	"regexp"
	"strconv"
	"strings"
)

var (
	rapidOCRBoxLine  = regexp.MustCompile(`^TextBox\[(\d+)\]\(\+padding\)\[score\([^)]*\),\[x: (-?\d+), y: (-?\d+)\], \[x: (-?\d+), y: (-?\d+)\], \[x: (-?\d+), y: (-?\d+)\], \[x: (-?\d+), y: (-?\d+)\]\]$`)
	rapidOCRTextLine = regexp.MustCompile(`^textLine\[(\d+)\]\((.*)\)$`)
)

// parseRapidOCRResultLog reads the RapidOcrOnnx 1.2.2 result log. TextBox
// coordinates include the detector padding, so padding is subtracted to recover
// pixels in the original image.
func parseRapidOCRResultLog(log string, padding int, bounds image.Rectangle) (Result, error) {
	section := log
	if idx := strings.LastIndex(log, "=====Start detect====="); idx >= 0 {
		section = log[idx:]
	}
	type box struct {
		rect image.Rectangle
	}
	boxes := map[int]box{}
	texts := map[int]string{}
	for _, line := range strings.Split(section, "\n") {
		line = strings.TrimSpace(line)
		if m := rapidOCRBoxLine.FindStringSubmatch(line); m != nil {
			idx, err := strconv.Atoi(m[1])
			if err != nil {
				return Result{}, err
			}
			pts := make([]image.Point, 0, 4)
			for i := 0; i < 4; i++ {
				x, errX := strconv.Atoi(m[2+i*2])
				y, errY := strconv.Atoi(m[3+i*2])
				if errX != nil || errY != nil {
					return Result{}, fmt.Errorf("rapidocr: invalid box coordinate in %q", line)
				}
				pts = append(pts, image.Pt(x-padding, y-padding))
			}
			boxes[idx] = box{rect: clampRapidOCRRect(pointsRect(pts), bounds)}
			continue
		}
		if m := rapidOCRTextLine.FindStringSubmatch(line); m != nil {
			idx, err := strconv.Atoi(m[1])
			if err != nil {
				return Result{}, err
			}
			texts[idx] = strings.TrimSpace(m[2])
		}
	}
	out := Result{Backend: "rapidocr"}
	var lines []string
	for i := 0; i < len(texts) || i < len(boxes); i++ {
		text := texts[i]
		if text == "" {
			continue
		}
		rect := boxes[i].rect
		lines = append(lines, text)
		out.Lines = append(out.Lines, Line{
			Text:  text,
			Rect:  rect,
			Words: splitLineWords(text, rect),
		})
		if i > 4096 {
			break
		}
	}
	out.Text = strings.Join(lines, "\n")
	return out, nil
}

func pointsRect(pts []image.Point) image.Rectangle {
	if len(pts) == 0 {
		return image.Rectangle{}
	}
	minX, minY := pts[0].X, pts[0].Y
	maxX, maxY := minX, minY
	for _, p := range pts[1:] {
		if p.X < minX {
			minX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	if maxX <= minX {
		maxX = minX + 1
	}
	if maxY <= minY {
		maxY = minY + 1
	}
	return image.Rect(minX, minY, maxX, maxY)
}

func clampRapidOCRRect(rect, bounds image.Rectangle) image.Rectangle {
	if bounds.Empty() {
		return rect
	}
	if rect.Min.X < bounds.Min.X {
		rect.Min.X = bounds.Min.X
	}
	if rect.Min.Y < bounds.Min.Y {
		rect.Min.Y = bounds.Min.Y
	}
	if rect.Max.X > bounds.Max.X {
		rect.Max.X = bounds.Max.X
	}
	if rect.Max.Y > bounds.Max.Y {
		rect.Max.Y = bounds.Max.Y
	}
	if rect.Max.X <= rect.Min.X || rect.Max.Y <= rect.Min.Y {
		return image.Rectangle{}
	}
	return rect
}
