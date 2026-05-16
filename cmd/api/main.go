package main

import (
	"github.com/volchkovski/empl-dept-api/internal/app"
	"log"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
