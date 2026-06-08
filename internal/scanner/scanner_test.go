package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanJSFiles_SkipNodeModules(t *testing.T) {
	root := t.TempDir()

	// 模擬專案結構：
	// root/
	//   src/
	//     main.js
	//     utils/
	//       helper.js
	//   node_modules/
	//     should_skip.js
	//   src/
	//     node_modules/
	//       inner_skip.js

	srcDir := filepath.Join(root, "src")
	if err := os.MkdirAll(filepath.Join(srcDir, "utils"), 0o755); err != nil {
		t.Fatalf("failed to mkdir utils: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "node_modules"), 0o755); err != nil {
		t.Fatalf("failed to mkdir root node_modules: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(srcDir, "node_modules"), 0o755); err != nil {
		t.Fatalf("failed to mkdir src node_modules: %v", err)
	}

	mustWrite := func(p string) {
		if err := os.WriteFile(p, []byte("console.log('test');"), 0o644); err != nil {
			t.Fatalf("failed to write file %s: %v", p, err)
		}
	}

	mainJS := filepath.Join(srcDir, "main.js")
	helperJS := filepath.Join(srcDir, "utils", "helper.js")
	skipRootJS := filepath.Join(root, "node_modules", "should_skip.js")
	skipInnerJS := filepath.Join(srcDir, "node_modules", "inner_skip.js")
	nonJS := filepath.Join(srcDir, "readme.txt")

	mustWrite(mainJS)
	mustWrite(helperJS)
	mustWrite(skipRootJS)
	mustWrite(skipInnerJS)
	mustWrite(nonJS)

	files, err := ScanJSFiles(root, "./src")
	if err != nil {
		t.Fatalf("ScanJSFiles returned error: %v", err)
	}

	got := map[string]bool{}
	for _, f := range files {
		got[filepath.Clean(f.Path)] = true
	}

	absMain, _ := filepath.Abs(mainJS)
	absHelper, _ := filepath.Abs(helperJS)
	absSkipRoot, _ := filepath.Abs(skipRootJS)
	absSkipInner, _ := filepath.Abs(skipInnerJS)

	if !got[filepath.Clean(absMain)] {
		t.Errorf("expected to find %s", absMain)
	}
	if !got[filepath.Clean(absHelper)] {
		t.Errorf("expected to find %s", absHelper)
	}

	if got[filepath.Clean(absSkipRoot)] {
		t.Errorf("should not include file in root node_modules: %s", absSkipRoot)
	}
	if got[filepath.Clean(absSkipInner)] {
		t.Errorf("should not include file in src/node_modules: %s", absSkipInner)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 js files, got %d", len(files))
	}
}
