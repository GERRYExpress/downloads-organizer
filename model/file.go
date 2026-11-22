package model

import (
	"log"
	"os"
	"path/filepath"
	"strings"
)

type File struct {
	Name      Name
	Extension Extension
}

type Name string
type Extension string

func NewFile(name string, extension string) File {
	return File{
		Name:      Name(name),
		Extension: Extension(extension),
	}
}

func NameToFile(fileName string) File {
	// If splitted string has more than 2 dots
	extension := filepath.Ext(fileName)

	// Remove the extension part from fileName
	name := strings.TrimSuffix(filepath.Base(fileName), extension)
	return NewFile(name, extension)
}

func GetFiles(path string) []File {
	var files []File
	entries, err := os.ReadDir(path)
	if err != nil {
		log.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, NameToFile(entry.Name()))
		}
	}

	return files
}
