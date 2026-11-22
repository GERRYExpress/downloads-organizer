package main

import (
	"downloads-organizer/model"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	homePath, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	downloadPath := filepath.Join(homePath, "Downloads")

	fmt.Println(downloadPath)
	_ = model.GetFiles(downloadPath)
}
