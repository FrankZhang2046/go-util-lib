package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var downloadPath = getDownloadDirectory()
	fmt.Printf("home directory: %s", downloadPath)
	fs.WalkDir(os.DirFS(downloadPath), ".", func(path string, d fs.DirEntry, err error) error {
		if err == nil {
			if d.IsDir() {
				var basePath = filepath.Join(downloadPath, path)
				if basePath != downloadPath {
					os.RemoveAll(filepath.Join(downloadPath, path))
				}
			} else {
				if !strings.HasPrefix(d.Name(), ".") {
					os.Remove(filepath.Join(downloadPath, path))
				}
			}
		}
		return nil
	})
}

func getDownloadDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println(err)
	}
	return filepath.Join(home, "/Downloads")
}
