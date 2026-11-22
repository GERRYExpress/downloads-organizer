package main

import (
	"downloads-organizer/model"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const path = "C:/Users/kritt/Downloads"

func main() {
	files := GetDownloadFiles()
	for _, file := range files {
		fmt.Printf("File name: %q, File extension: %q", file.Name, file.Extension)
		fmt.Println()
	}
}

func GetDownloadFiles() []model.File {
	files := make([]model.File, 0)
	entries, err := os.ReadDir(path)
	if err != nil {
		log.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, ConvertToType(entry.Name()))
		}
	}

	return files
}

func ConvertToType(fileName string) model.File {
	splittedString := strings.Split(fileName, ".")
	var result model.File
	// If splitted string has more than 2 dots
	extension := filepath.Ext(fileName)
	if len(splittedString) > 2 {
		var nameBuilder strings.Builder
		for i := range splittedString {
			// If index is at the extension position
			if i == len(splittedString)-1 {
				break
			}
			// Concatenate file name
			if i > 0 {
				// Re-concatenate the removed dot
				nameBuilder.WriteRune('.')
			}
			nameBuilder.WriteString(splittedString[i])
		}

		name := nameBuilder.String()
		result = model.NewFile(name, extension)
	} else {
		name := splittedString[0]
		result = model.NewFile(name, extension)
	}
	return result
}
