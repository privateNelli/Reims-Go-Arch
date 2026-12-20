//go:build !windows && !linux

package ocr

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"strings"
)

type RapidOCREngine struct{}

func NewRapidOCREngine(_ string) (*RapidOCREngine, error) {
	return nil, errors.New("rapidocr loader is only supported on Windows and Linux")
}

func (e *RapidOCREngine) Name() string      { return "rapidocr" }
func (e *RapidOCREngine) MaxDimension() int { return 4096 }
func (e *RapidOCREngine) Recognize(_ context.Context, _ image.Image) (Result, error) {
	return Result{}, errors.New("rapidocr loader is only supported on Windows and Linux")
}
func (e *RapidOCREngine) Close() error { return nil }

func rapidOCRLoaderSupported() bool { return false }

func IsRapidOCRInstalled(dataDir string) bool {
	if strings.TrimSpace(dataDir) == "" {
		return false
	}
	dir := filepath.Join(strings.TrimSpace(dataDir), "ocr")
	unlockDir := lockRapidOCRDir(dir)
	defer unlockDir()
	reqNames := []string{rapidOCRLibraryName(), "ch_PP-OCRv4_det_infer.onnx", "ch_PP-OCRv4_rec_infer.onnx", "ppocr_keys_v1.txt"}
	optNames := []string{"ch_ppocr_mobile_v2.0_cls_infer.onnx", rapidOCRRuntimeLibraryName()}
	for _, f := range reqNames {
		if st, err := os.Stat(filepath.Join(dir, f)); err != nil || st.IsDir() || st.Size() == 0 {
			return false
		}
	}
	return verifyRapidOCRManifest(dir, reqNames, optNames) == nil
}
