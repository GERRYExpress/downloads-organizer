package pkg

import (
	"downloads-organizer/internal/model"
	"log"
	"os"
	"path/filepath"
)

type Reader interface {
	GetDownloadPath() string
	OrganizeFiles()
}

type Writer interface {
	Mkdir(extension model.Extension) string
	MoveFile(from, to string)
}

// Get Download path e.g. "C:\Users\GERRY\Downloads"
func GetDownloadPath() string {
	homePath, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	return filepath.Join(homePath, "Downloads")
}

// Create folders with extension name e.g. ".exe", ".pdf"
// Moves
func OrganizeFiles(r Reader, w Writer) {
	downloadpath := r.GetDownloadPath()
	files := model.ReadFiles(downloadpath)
	exts := model.ReadExts(files)
	for _, ext := range exts {
		w.Mkdir(ext)
	}
	for _, file := range files {
		from := filepath.Join(downloadpath, string(file.Name))
		to := filepath.Join(downloadpath, string(file.Extension))
		w.MoveFile(from, to)
	}
}

func Mkdir(extension model.Extension, r Reader) string {
	downloadpath := r.GetDownloadPath()
	path := filepath.Join(downloadpath, string(extension))
	err := os.Mkdir(path, os.ModeDir)
	if err != nil {
		log.Fatalf("An error occurred: %e", err)
	}
	return path
}

func MoveFile(from, to string) {
	err := os.Rename(from, to)
	if err != nil {
		log.Fatalf("An error occurred: %e", err)
	}
}
