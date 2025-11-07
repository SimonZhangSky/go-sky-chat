package main

import (
	"go-sky-chat/internal/state"
	"go-sky-chat/internal/ui/pages"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	state.InitSession()

	a := app.NewWithID("go.sky.chat.client")

	w := a.NewWindow("Go Sky Chat")
	w.Resize(fyne.NewSize(400, 600))

	pages.ShowLoginPage(w)

	// ShowAndRun 阻塞主线程
	log.Println("Starting chat client...")
	w.ShowAndRun()
}
