package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	var oldestFile string
	var oldestTime time.Time
	filepath.Walk("D:/", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || filepath.Ext(path) != ".go" {
			return nil
		}
		if oldestFile == "" || info.ModTime().Before(oldestTime) {
			oldestFile = path
			oldestTime = info.ModTime()
		}
		return nil
	})

	if oldestFile != "" {
		fmt.Println("Oldest .go file ;", oldestFile, "modified:", oldestTime)
	} else {
		fmt.Println("no go files found")
	}
}
