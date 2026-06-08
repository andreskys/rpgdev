package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type FileInfo struct {
	Path string
}

// ScanJSFiles 會從 projectRoot/sourceDir 開始遞迴掃描，
// 找出所有 .js 檔案，並且不會進入任何名為 node_modules 的子目錄。
func ScanJSFiles(projectRoot, sourceDir string) ([]FileInfo, error) {
	if projectRoot == "" {
		return nil, fmt.Errorf("projectRoot is empty")
	}
	if sourceDir == "" {
		sourceDir = "./src"
	}

	startDir := filepath.Join(projectRoot, sourceDir)

	entries := make([]FileInfo, 0, 32)

	err := filepath.WalkDir(startDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 跳過所有名為 node_modules 的子目錄
		if d.IsDir() && strings.EqualFold(d.Name(), "node_modules") {
			return filepath.SkipDir
		}

		if d.IsDir() {
			return nil
		}

		if strings.HasSuffix(strings.ToLower(d.Name()), ".js") {
			abs, err := filepath.Abs(path)
			if err != nil {
				return err
			}
			entries = append(entries, FileInfo{Path: abs})
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return entries, nil
}
