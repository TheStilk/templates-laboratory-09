package directory

import (
	"fmt"
	"lab09/component"
)

type Directory struct {
	name     string
	children []component.Component
}

func NewDirectory(name string) *Directory {
	return &Directory{name: name}
}

func (d *Directory) Name() string {
	return d.name
}

func (d *Directory) Size() int {
	total := 0
	for _, child := range d.children {
		total += child.Size()
	}
	return total
}

func (d *Directory) Add(c component.Component) {
	d.children = append(d.children, c)
}

func (d *Directory) Display(indent int) {
	fmt.Printf("%s+ %s (%d bytes)\n", spaces(indent), d.name, d.Size())
	for _, child := range d.children {
		child.Display(indent + 1)
	}
}

func spaces(n int) string {
	result := ""

	for range n {
		result += "  "
	}
	return result
}
