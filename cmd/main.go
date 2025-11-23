package main

import (
	"github.com/martyushova/pull-request/internal/app"
)

func main() {
	application := app.NewApp()
	application.Run()
}
