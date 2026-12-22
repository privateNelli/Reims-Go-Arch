//go:build linux && cgo

package ocr

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>

typedef void *OCR_HANDLE;
typedef char OCR_BOOL;

typedef struct {
	int padding;
	int maxSideLen;
	float boxScoreThresh;
	float boxThresh;
	float unClipRatio;
	int doAngle;
	int mostAngle;
} OCR_PARAM;

static void *rapid_dlopen(const char *path) { return dlopen(path, RTLD_NOW | RTLD_LOCAL); }
static void *rapid_dlopen_global(const char *path) { return dlopen(path, RTLD_NOW | RTLD_GLOBAL); }
static void *rapid_dlsym(void *handle, const char *name) { return dlsym(handle, name); }
static int rapid_dlclose(void *handle) { return dlclose(handle); }
static const char *rapid_dlerror(void) { return dlerror(); }

static OCR_HANDLE rapid_call_init(void *fn, const char *det, const char *cls, const char *rec, const char *keys, int threads) {
	return ((OCR_HANDLE (*)(const char *, const char *, const char *, const char *, int))fn)(det, cls, rec, keys, threads);
}

static OCR_BOOL rapid_call_detect(void *fn, OCR_HANDLE handle, const char *dir, const char *name, OCR_PARAM *param) {
	return ((OCR_BOOL (*)(OCR_HANDLE, const char *, const char *, OCR_PARAM *))fn)(handle, dir, name, param);
}

static void rapid_call_enable(void *fn, OCR_HANDLE handle, const char *dir, const char *name) {
	((void (*)(OCR_HANDLE, const char *, const char *))fn)(handle, dir, name);
}

static void rapid_call_destroy(void *fn, OCR_HANDLE handle) {
	((void (*)(OCR_HANDLE))fn)(handle);
}

static void rapid_flush(void) { fflush(NULL); }
*/
import "C"

import (
	"bytes"
	"context"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"
)

const rapidOCRLinuxPadding = 50

// RapidOCREngine loads the Apache-2.0 RapidOcrOnnx 1.2.2 Linux C library.
// That release exports text through OcrGetResult and writes boxes to the
// result log enabled on the C handle's OcrLite object.
type RapidOCREngine struct {
	mu         sync.Mutex
	closed     bool
	lib        unsafe.Pointer
	handle     C.OCR_HANDLE
	detect     unsafe.Pointer
	destroy    unsafe.Pointer
	workDir    string
	loadCopy   string
	runtimeLib unsafe.Pointer
}

type RapidOCRPaths struct {
	Dir      string
	Library  string
	Runtime  string
	DetModel string
	ClsModel string
	RecModel string
	KeysPath string
}

func NewRapidOCREngine(dataDir string) (*RapidOCREngine, error) {
	ocrDir := filepath.Join(strings.TrimSpace(dataDir), "ocr")
	unlockDir := lockRapidOCRDir(ocrDir)
	paths, err := resolveRapidOCRPathsLocked(dataDir)
	unlockDir()
	if err != nil {
		return nil, err
	}
	var runtimeLib unsafe.Pointer
	if st, statErr := os.Stat(paths.Runtime); statErr == nil && !st.IsDir() && st.Size() > 0 {
		cRuntime := C.CString(paths.Runtime)
		runtimeLib = C.rapid_dlopen_global(cRuntime)
		C.free(unsafe.Pointer(cRuntime))
		if runtimeLib == nil {
			return nil, fmt.Errorf("load %s: %s", rapidOCRRuntimeLibraryName(), C.GoString(C.rapid_dlerror()))
		}
	} else if rapidOCRNeedsRuntimeLibrary(paths.Library) {
		return nil, fmt.Errorf("missing RapidOCR dependency %s required by %s", rapidOCRRuntimeLibraryName(), rapidOCRLibraryName())
	}
	loadPath, loadCopy, err := prepareRapidOCRLibrary(paths.Library, paths.Runtime)
	if err != nil {
		if runtimeLib != nil {
			C.rapid_dlclose(runtimeLib)
		}
		return nil, err
	}
	cPath := C.CString(loadPath)
	lib := C.rapid_dlopen(cPath)
	C.free(unsafe.Pointer(cPath))
	if lib == nil {
		if loadCopy != "" {
			_ = os.Remove(loadCopy)
		}
		if runtimeLib != nil {
			C.rapid_dlclose(runtimeLib)
		}
		return nil, fmt.Errorf("load %s: %s", rapidOCRLibraryName(), C.GoString(C.rapid_dlerror()))
	}
	cleanupLoad := func() {
		C.rapid_dlclose(lib)
		if loadCopy != "" {
			dir := filepath.Dir(loadCopy)
			if strings.HasPrefix(filepath.Base(dir), "reims-rapidocr-lib-") {
				_ = os.RemoveAll(dir)
			} else {
				_ = os.Remove(loadCopy)
			}
		}
		if runtimeLib != nil {
			C.rapid_dlclose(runtimeLib)
		}
	}
	initFn, err := rapidOCRSymbol(lib, "OcrInit")
	if err != nil {
		cleanupLoad()
		return nil, err
	}
	detectFn, err := rapidOCRSymbol(lib, "OcrDetect")
	if err != nil {
		cleanupLoad()
		return nil, err
	}
	destroyFn, err := rapidOCRSymbol(lib, "OcrDestroy")
	if err != nil {
		cleanupLoad()
		return nil, err
	}
	enableFn, err := rapidOCRSymbol(lib, "_ZN7OcrLite15enableResultTxtEPKcS1_")
	if err != nil {
		cleanupLoad()
		return nil, err
	}

	clsPath := ""
	if st, statErr := os.Stat(paths.ClsModel); statErr == nil && !st.IsDir() && st.Size() > 0 {
		clsPath = paths.ClsModel
	}
	det := C.CString(paths.DetModel)
	cls := C.CString(clsPath)
	rec := C.CString(paths.RecModel)
	keys := C.CString(paths.KeysPath)
	handle := C.rapid_call_init(initFn, det, cls, rec, keys, 4)
	C.free(unsafe.Pointer(det))
	C.free(unsafe.Pointer(cls))
	C.free(unsafe.Pointer(rec))
	C.free(unsafe.Pointer(keys))
	if handle == nil {
		cleanupLoad()
		return nil, errors.New("OcrInit returned null handle")
	}

	workDir, err := os.MkdirTemp("", "reims-rapidocr-*")
	if err != nil {
		C.rapid_call_destroy(destroyFn, handle)
		cleanupLoad()
		return nil, err
	}
	dirArg := C.CString(workDir + string(os.PathSeparator))
	nameArg := C.CString("frame.png")
	C.rapid_call_enable(enableFn, handle, dirArg, nameArg)
	C.free(unsafe.Pointer(dirArg))
	C.free(unsafe.Pointer(nameArg))

	return &RapidOCREngine{
		lib:        lib,
		handle:     handle,
		detect:     detectFn,
		destroy:    destroyFn,
		workDir:    workDir,
		loadCopy:   loadCopy,
		runtimeLib: runtimeLib,
	}, nil
}

func rapidOCRSymbol(lib unsafe.Pointer, name string) (unsafe.Pointer, error) {
	cName := C.CString(name)
	sym := C.rapid_dlsym(lib, cName)
	C.free(unsafe.Pointer(cName))
	if sym == nil {
		return nil, fmt.Errorf("%s missing export %s", rapidOCRLibraryName(), name)
	}
	return sym, nil
}

func (e *RapidOCREngine) Name() string      { return "rapidocr" }
func (e *RapidOCREngine) MaxDimension() int { return 4096 }

func (e *RapidOCREngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	if e.handle != nil && e.destroy != nil {
		C.rapid_call_destroy(e.destroy, e.handle)
		e.handle = nil
	}
	if e.lib != nil {
		C.rapid_dlclose(e.lib)
		e.lib = nil
	}
	if e.runtimeLib != nil {
		C.rapid_dlclose(e.runtimeLib)
		e.runtimeLib = nil
	}
	if e.workDir != "" {
		_ = os.RemoveAll(e.workDir)
		e.workDir = ""
	}
	if e.loadCopy != "" {
		dir := filepath.Dir(e.loadCopy)
		if strings.HasPrefix(filepath.Base(dir), "reims-rapidocr-lib-") {
			_ = os.RemoveAll(dir)
		} else {
			_ = os.Remove(e.loadCopy)
		}
		e.loadCopy = ""
	}
	return nil
}

func (e *RapidOCREngine) Recognize(ctx context.Context, img image.Image) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if img == nil {
		return Result{}, errors.New("rapidocr: nil image")
	}
	bounds := img.Bounds()
	if bounds.Empty() {
		return Result{}, errors.New("rapidocr: empty image")
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		return Result{}, fmt.Errorf("rapidocr encode png: %w", err)
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || e.handle == nil {
		return Result{}, errors.New("rapidocr: engine is closed")
	}
	imgPath := filepath.Join(e.workDir, "frame.png")
	if err := os.WriteFile(imgPath, pngBuf.Bytes(), 0o644); err != nil {
		return Result{}, err
	}
	param := C.OCR_PARAM{
		padding:        rapidOCRLinuxPadding,
		maxSideLen:     C.int(rapidOCRMaxSideLen(bounds)),
		boxScoreThresh: 0.5,
		boxThresh:      0.3,
		unClipRatio:    1.6,
		doAngle:        0,
		mostAngle:      0,
	}
	// RapidOcrOnnx opens frame.png-result.txt once in enableResultTxt and keeps
	// that FILE* for later detects. Unlinking the path would make the next
	// os.ReadFile miss the log even though the library still writes to the fd.
	// parseRapidOCRResultLog already keeps only the last detect section.
	resultPath := filepath.Join(e.workDir, "frame.png-result.txt")
	dirArg := C.CString(e.workDir + string(os.PathSeparator))
	nameArg := C.CString("frame.png")
	ok := C.rapid_call_detect(e.detect, e.handle, dirArg, nameArg, &param)
	C.free(unsafe.Pointer(dirArg))
	C.free(unsafe.Pointer(nameArg))
	C.rapid_flush()
	if ok == 0 {
		return Result{Backend: "rapidocr"}, nil
	}

	raw, err := os.ReadFile(resultPath)
	if err != nil {
		return Result{}, fmt.Errorf("rapidocr result log: %w", err)
	}
	result, err := parseRapidOCRResultLog(string(raw), rapidOCRLinuxPadding, image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

func ResolveRapidOCRPaths(dataDir string) (RapidOCRPaths, error) {
	trimmed := strings.TrimSpace(dataDir)
	if trimmed == "" {
		return RapidOCRPaths{}, errors.New("missing RapidOCR data directory")
	}
	unlockDir := lockRapidOCRDir(filepath.Join(trimmed, "ocr"))
	defer unlockDir()
	return resolveRapidOCRPathsLocked(trimmed)
}

func resolveRapidOCRPathsLocked(dataDir string) (RapidOCRPaths, error) {
	trimmed := strings.TrimSpace(dataDir)
	if trimmed == "" {
		return RapidOCRPaths{}, errors.New("missing RapidOCR data directory")
	}
	dir := filepath.Join(trimmed, "ocr")
	p := RapidOCRPaths{
		Dir:      dir,
		Library:  filepath.Join(dir, rapidOCRLibraryName()),
		Runtime:  filepath.Join(dir, rapidOCRRuntimeLibraryName()),
		DetModel: filepath.Join(dir, "ch_PP-OCRv4_det_infer.onnx"),
		ClsModel: filepath.Join(dir, "ch_ppocr_mobile_v2.0_cls_infer.onnx"),
		RecModel: filepath.Join(dir, "ch_PP-OCRv4_rec_infer.onnx"),
		KeysPath: filepath.Join(dir, "ppocr_keys_v1.txt"),
	}
	for _, req := range []string{p.Library, p.DetModel, p.RecModel, p.KeysPath} {
		if st, err := os.Stat(req); err != nil || st.IsDir() || st.Size() == 0 {
			return RapidOCRPaths{}, fmt.Errorf("missing RapidOCR file %s", filepath.Base(req))
		}
	}
	reqNames := []string{rapidOCRLibraryName(), "ch_PP-OCRv4_det_infer.onnx", "ch_PP-OCRv4_rec_infer.onnx", "ppocr_keys_v1.txt"}
	optNames := []string{"ch_ppocr_mobile_v2.0_cls_infer.onnx"}
	if rapidOCRNeedsRuntimeLibrary(p.Library) {
		if st, err := os.Stat(p.Runtime); err != nil || st.IsDir() || st.Size() == 0 {
			return RapidOCRPaths{}, fmt.Errorf("missing RapidOCR dependency %s required by %s", rapidOCRRuntimeLibraryName(), rapidOCRLibraryName())
		}
		reqNames = append(reqNames, rapidOCRRuntimeLibraryName())
	} else {
		optNames = append(optNames, rapidOCRRuntimeLibraryName())
	}
	if err := verifyRapidOCRManifest(dir, reqNames, optNames); err != nil {
		return RapidOCRPaths{}, err
	}
	return p, nil
}

func rapidOCRLoaderSupported() bool { return true }

func IsRapidOCRInstalled(dataDir string) bool {
	if strings.TrimSpace(dataDir) == "" {
		return false
	}
	_, err := ResolveRapidOCRPaths(dataDir)
	return err == nil
}

// prepareRapidOCRLibrary copies a library that requests an executable stack.
// Official RapidOcrOnnx 1.2.2 Linux builds set GNU_STACK executable, and current
// glibc refuses to dlopen those objects. The attested original stays unchanged.
func prepareRapidOCRLibrary(path, runtimePath string) (string, string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", "", err
	}
	needsClear, err := rapidOCRNeedsExecStackClear(abs)
	if err != nil {
		return "", "", err
	}
	if !needsClear {
		return abs, "", nil
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return "", "", err
	}
	if err := clearELFExecStack(raw); err != nil {
		return "", "", err
	}
	copyPath, err := writeRapidOCRLibraryCopy(filepath.Dir(abs), raw)
	if err == nil {
		return copyPath, copyPath, nil
	}
	priv, mkErr := os.MkdirTemp("", "reims-rapidocr-lib-*")
	if mkErr != nil {
		return "", "", err
	}
	if runtimePath != "" {
		if runtimeRaw, readErr := os.ReadFile(runtimePath); readErr == nil {
			_ = os.WriteFile(filepath.Join(priv, rapidOCRRuntimeLibraryName()), runtimeRaw, 0o644)
		}
	}
	copyPath, writeErr := writeRapidOCRLibraryCopy(priv, raw)
	if writeErr != nil {
		_ = os.RemoveAll(priv)
		return "", "", writeErr
	}
	return copyPath, copyPath, nil
}

func writeRapidOCRLibraryCopy(dir string, raw []byte) (string, error) {
	tmp, err := os.CreateTemp(dir, "reims-rapidocr-*.so")
	if err != nil {
		return "", err
	}
	copyPath := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(copyPath)
		return "", err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(copyPath)
		return "", err
	}
	return copyPath, nil
}

func rapidOCRNeedsExecStackClear(path string) (bool, error) {
	f, err := elf.Open(path)
	if err != nil {
		return false, fmt.Errorf("inspect %s: %w", filepath.Base(path), err)
	}
	defer f.Close()
	for _, prog := range f.Progs {
		if prog.Type == elf.PT_GNU_STACK && prog.Flags&elf.PF_X != 0 {
			return true, nil
		}
	}
	return false, nil
}

func clearELFExecStack(raw []byte) error {
	if len(raw) < 64 || string(raw[:4]) != "\x7fELF" || raw[4] != 2 || raw[5] != 1 {
		return errors.New("rapidocr library is not a little-endian ELF64 object")
	}
	phoff := binary.LittleEndian.Uint64(raw[32:40])
	phentsize := binary.LittleEndian.Uint16(raw[54:56])
	phnum := binary.LittleEndian.Uint16(raw[56:58])
	const ptGNUStack = 0x6474e551
	for i := 0; i < int(phnum); i++ {
		off := int(phoff) + i*int(phentsize)
		if off < 0 || off+8 > len(raw) {
			return errors.New("rapidocr library has a truncated program header")
		}
		pType := binary.LittleEndian.Uint32(raw[off : off+4])
		if pType != ptGNUStack {
			continue
		}
		flags := binary.LittleEndian.Uint32(raw[off+4 : off+8])
		binary.LittleEndian.PutUint32(raw[off+4:off+8], flags&^1)
		return nil
	}
	return errors.New("rapidocr library is missing GNU_STACK")
}
