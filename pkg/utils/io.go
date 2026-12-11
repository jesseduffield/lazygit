package utils

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func ForEachLineInFile(path string, f func(string, int)) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	forEachLineInStream(file, f)

	return nil
}

func forEachLineInStream(reader io.Reader, f func(string, int)) {
	bufferedReader := bufio.NewReader(reader)
	for i := 0; true; i++ {
		line, _ := bufferedReader.ReadString('\n')
		if len(line) == 0 {
			break
		}
		f(line, i)
	}
}

// RelPathInside returns the path of path relative to dir, and whether path is
// dir itself or inside it
func RelPathInside(dir string, path string) (string, bool) {
	rel, err := filepath.Rel(dir, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", false
	}
	return rel, true
}

// NearestExistingDir returns path if it is a directory, and otherwise the
// closest of its parent directories that exists. path must be absolute.
func NearestExistingDir(path string) string {
	for {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path
		}
		parent := filepath.Dir(path)
		if parent == path {
			return path
		}
		path = parent
	}
}
