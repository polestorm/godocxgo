package project

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestLibraryImports sprawdza, że pakiety biblioteki nie sięgają po system plików, sieć, procesy ani po czytniki
// ZIP i XML z biblioteki standardowej.
// REQ: SAFE-001
func TestLibraryImports(t *testing.T) {
	forbidden := map[string]bool{
		"os": true, "net": true, "net/http": true, "os/exec": true, "syscall": true, "unsafe": true, "plugin": true,
		"archive/zip": true, "compress/flate": true, "encoding/xml": true, "fmt": true,
	}
	files := 0
	for _, dir := range []string{"docx", "mdwriter", "internal/opc"} {
		filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
			if err != nil {
				t.Error(err)
				return nil
			}
			files++
			for _, imp := range f.Imports {
				if path, _ := strconv.Unquote(imp.Path.Value); forbidden[path] {
					t.Errorf("%s importuje %s", p, path)
				}
			}
			return nil
		})
	}
	if files == 0 {
		t.Fatal("nie znaleziono plików biblioteki")
	}
}
