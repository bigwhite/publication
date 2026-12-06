package main

import (
	"log"
	"os"

	"mlkem-demo/internal/kemdemo"
)

func main() {
	if err := kemdemo.Run(os.Stdout); err != nil {
		log.Fatal(err)
	}
}