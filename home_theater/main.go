package main

import (
	"fmt"
	"lab09/facade"
)

func main() {
	theater := facade.NewHomeTheaterFacade()

	fmt.Println("--- Start watching movie ---")
	for _, msg := range theater.WatchMovie() {
		fmt.Println(msg)
	}

	fmt.Println("\n--- End of movie ---")
	for _, msg := range theater.EndMovie() {
		fmt.Println(msg)
	}
}
