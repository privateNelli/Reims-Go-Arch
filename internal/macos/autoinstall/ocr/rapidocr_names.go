package ocr

import (
	"image"
	"runtime"
)

// rapidOCRMaxSideLen keeps Recovery terminal glyphs large enough to read.
// RapidOCR shrinks the long side to this limit before detection. The upstream
// default of 1024 turns a 4K guest framebuffer into unreadable text.
func rapidOCRMaxSideLen(bounds image.Rectangle) int {
	side := bounds.Dx()
	if bounds.Dy() > side {
		side = bounds.Dy()
	}
	if side < 1024 {
		return 1024
	}
	if side > 2560 {
		return 2560
	}
	return side
}

// rapidOCRLibraryName is the RapidOcrOnnx shared library expected in <dataDir>/ocr/.
func rapidOCRLibraryName() string {
	if runtime.GOOS == "windows" {
		return "RapidOcrOnnx.dll"
	}
	return "libRapidOcrOnnx.so"
}

// rapidOCRRuntimeLibraryName is the optional ONNX Runtime library loaded beside
// RapidOcrOnnx when that library does not link ONNX Runtime statically.
func rapidOCRRuntimeLibraryName() string {
	if runtime.GOOS == "windows" {
		return "onnxruntime.dll"
	}
	return "libonnxruntime.so"
}
