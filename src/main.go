package main

import "github.com/nomad-pixel/gui-go/src/ui"

func main() {
	todoApp := ui.NewTodoApp()
	todoApp.Run()
}
