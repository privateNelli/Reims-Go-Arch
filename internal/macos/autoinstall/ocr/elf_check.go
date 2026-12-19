package ocr

import (
	"debug/elf"
	"strings"
)

// elfImportsLibrary reports whether path is an ELF shared library whose
// DT_NEEDED entries include a name containing target.
func elfImportsLibrary(path, target string) bool {
	f, err := elf.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	libs, err := f.ImportedLibraries()
	if err != nil {
		return false
	}
	want := strings.ToLower(strings.TrimSpace(target))
	for _, lib := range libs {
		if strings.Contains(strings.ToLower(lib), want) {
			return true
		}
	}
	return false
}

func rapidOCRNeedsRuntimeLibrary(path string) bool {
	if rapidOCRLibraryName() == "RapidOcrOnnx.dll" {
		return dllImportsLibrary(path, "onnxruntime.dll")
	}
	return elfImportsLibrary(path, "onnxruntime")
}
