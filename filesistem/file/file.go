package file

import "fmt"

type File struct {
	name string
	size int
}

func NewFile(name string, size int) *File {
	return &File{name: name, size: size}
}

func (f *File) Name() string {
	return f.name
}

func (f *File) Size() int {
	return f.size
}

func (f *File) Display(indent int) {
	fmt.Printf("%s- %s (%d bytes)\n", spaces(indent), f.name, f.size)
}

func spaces(n int) string {
	result := ""

	for range n {
		result += "  "
	}
	return result
}
