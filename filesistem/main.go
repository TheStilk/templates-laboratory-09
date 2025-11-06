package main

import (
	"lab09/component"
	"lab09/directory"
	"lab09/file"
)

func main() {
	root := directory.NewDirectory("root")
	home := directory.NewDirectory("home")
	user := directory.NewDirectory("user")
	doc := file.NewFile("readme.txt", 1024)
	img := file.NewFile("photo.jpg", 2048)

	user.Add(doc)
	user.Add(img)
	home.Add(user)
	root.Add(home)

	var fs component.Component = root
	fs.Display(0)
}
