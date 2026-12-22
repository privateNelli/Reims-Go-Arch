//go:build linux && cgo

package ocr

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRapidOCRLinuxRecognizesSampleText(t *testing.T) {
	lib := strings.TrimSpace(os.Getenv("REIMS_RAPIDOCR_LIB"))
	models := strings.TrimSpace(os.Getenv("REIMS_RAPIDOCR_MODELS"))
	sample := strings.TrimSpace(os.Getenv("REIMS_RAPIDOCR_IMAGE"))
	if lib == "" || models == "" || sample == "" {
		t.Skip("set REIMS_RAPIDOCR_LIB, REIMS_RAPIDOCR_MODELS, and REIMS_RAPIDOCR_IMAGE to run the Linux RapidOCR smoke test")
	}
	dataDir := t.TempDir()
	ocrDir := filepath.Join(dataDir, "ocr")
	if err := os.MkdirAll(ocrDir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		rapidOCRLibraryName():                 lib,
		"ch_PP-OCRv4_det_infer.onnx":          filepath.Join(models, "ch_PP-OCRv4_det_infer.onnx"),
		"ch_ppocr_mobile_v2.0_cls_infer.onnx": filepath.Join(models, "ch_ppocr_mobile_v2.0_cls_infer.onnx"),
		"ch_PP-OCRv4_rec_infer.onnx":          filepath.Join(models, "ch_PP-OCRv4_rec_infer.onnx"),
		"ppocr_keys_v1.txt":                   filepath.Join(models, "ppocr_keys_v1.txt"),
	}
	hashes := map[string]string{}
	for name, src := range files {
		raw, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(ocrDir, name)
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		_, sum := VerifyFileSHA256(dst, "")
		if sum == "" {
			t.Fatalf("hash %s", name)
		}
		hashes[name] = sum
	}
	if err := writeRapidOCRManifest(ocrDir, hashes); err != nil {
		t.Fatal(err)
	}
	if !IsRapidOCRInstalled(dataDir) {
		t.Fatal("staged Linux RapidOCR bundle was not detected")
	}
	eng, err := NewRapidOCREngine(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()

	f, err := os.Open(sample)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	got, err := eng.Recognize(context.Background(), img)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Text, "Install") || !strings.Contains(got.Text, "Tahoe") {
		t.Fatalf("recognized text = %q", got.Text)
	}
	if len(got.Lines) == 0 || got.Lines[0].Rect.Empty() {
		t.Fatalf("expected a text box, got %+v", got)
	}
	again, err := eng.Recognize(context.Background(), img)
	if err != nil {
		t.Fatalf("second recognize: %v", err)
	}
	if !strings.Contains(again.Text, "Install") || !strings.Contains(again.Text, "Tahoe") {
		t.Fatalf("second recognized text = %q", again.Text)
	}
}

func TestRapidOCRLinuxReadsRecoveryTerminal(t *testing.T) {
	lib := strings.TrimSpace(os.Getenv("REIMS_RAPIDOCR_LIB"))
	models := strings.TrimSpace(os.Getenv("REIMS_RAPIDOCR_MODELS"))
	sample := strings.TrimSpace(os.Getenv("REIMS_RAPIDOCR_TERMINAL_IMAGE"))
	if lib == "" || models == "" || sample == "" {
		t.Skip("set REIMS_RAPIDOCR_LIB, REIMS_RAPIDOCR_MODELS, and REIMS_RAPIDOCR_TERMINAL_IMAGE to OCR a Recovery terminal frame")
	}
	dataDir := t.TempDir()
	ocrDir := filepath.Join(dataDir, "ocr")
	if err := os.MkdirAll(ocrDir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		rapidOCRLibraryName():                 lib,
		"ch_PP-OCRv4_det_infer.onnx":          filepath.Join(models, "ch_PP-OCRv4_det_infer.onnx"),
		"ch_ppocr_mobile_v2.0_cls_infer.onnx": filepath.Join(models, "ch_ppocr_mobile_v2.0_cls_infer.onnx"),
		"ch_PP-OCRv4_rec_infer.onnx":          filepath.Join(models, "ch_PP-OCRv4_rec_infer.onnx"),
		"ppocr_keys_v1.txt":                   filepath.Join(models, "ppocr_keys_v1.txt"),
	}
	hashes := map[string]string{}
	for name, src := range files {
		raw, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(ocrDir, name)
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		_, sum := VerifyFileSHA256(dst, "")
		hashes[name] = sum
	}
	if err := writeRapidOCRManifest(ocrDir, hashes); err != nil {
		t.Fatal(err)
	}
	eng, err := NewRapidOCREngine(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	f, err := os.Open(sample)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	got, err := eng.Recognize(context.Background(), img)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Text, "-bash-3.2#") {
		t.Fatalf("terminal prompt missing from OCR text %q", got.Text)
	}
}
