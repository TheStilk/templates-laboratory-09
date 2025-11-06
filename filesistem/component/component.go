package component

type Component interface {
	Name() string
	Size() int
	Display(indent int)
}
