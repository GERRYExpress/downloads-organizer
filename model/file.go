package model

type File struct {
	Name      Name
	Extension Extension
}

type Name string
type Extension string

func NewName(name string) Name {
	return Name(name)
}

func NewExtension(extension string) Extension {
	return Extension(extension)
}

func NewFile(name string, extension string) File {
	return File{
		Name:      NewName(name),
		Extension: NewExtension(extension),
	}
}
