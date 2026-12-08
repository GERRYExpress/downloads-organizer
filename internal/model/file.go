package model

import (
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type File struct {
	Name      Name
	Extension Extension
}

type Name string
type Extension string

func NewFile(name string, extension string) *File {
	return &File{
		Name:      Name(name),
		Extension: Extension(extension),
	}
}

func ToFile(fileName string) *File {
	// If splitted string has more than 2 dots
	extension := filepath.Ext(fileName)

	// Remove the extension part from fileName
	name := strings.TrimSuffix(filepath.Base(fileName), extension)
	return NewFile(name, extension)
}

func ReadFiles(path string) []File {
	var files []File
	entries, err := os.ReadDir(path)
	if err != nil {
		log.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			filename := entry.Name()
			files = append(files, *ToFile(filename))
		}
	}
	return files
}

// Read files
// Return Non-duplicated file extension as slice
func ReadExts(files []File) []Extension {
	extensions := make([]Extension, 0)
	for _, file := range files {
		extensions = append(extensions, file.Extension)
	}
	slices.Sort(extensions)
	return slices.Compact(extensions)
}
